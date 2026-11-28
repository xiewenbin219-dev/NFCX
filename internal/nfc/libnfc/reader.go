// Package libnfc implements the NFC reader contracts through a narrow C shim.
// Native support is compiled only with the "libnfc" build tag.
package libnfc

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/BennyThink/NFCX/internal/mifare"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// Backend owns the native implementation used to enumerate and create readers.
type Backend struct {
	native nativeDriver
}

// NewBackend creates a backend for the current build. Without the libnfc build
// tag it remains available but returns nfc.ErrUnsupported from native calls.
func NewBackend() *Backend {
	return &Backend{native: platformNative()}
}

// NewReader creates a closed libnfc Reader.
func NewReader() *Reader {
	return NewBackend().NewReader()
}

// NewReader creates a closed Reader sharing this backend's native driver.
func (b *Backend) NewReader() *Reader {
	return &Reader{native: b.native}
}

// ListDevices returns discovered connstrings. libnfc cannot reliably provide a
// friendly name without opening a device, so Name falls back to ConnString.
func (b *Backend) ListDevices(ctx context.Context) ([]nfc.DeviceInfo, error) {
	if err := contextError(ctx, "list devices"); err != nil {
		return nil, err
	}
	devices, result := b.native.listDevices()
	if err := contextError(ctx, "list devices"); err != nil {
		return nil, err
	}
	if err := result.err("list devices"); err != nil {
		return nil, err
	}
	return append([]nfc.DeviceInfo(nil), devices...), nil
}

// Reader serializes every ordinary call for one native device. abort is the
// sole native operation allowed to run concurrently with an in-flight call.
type Reader struct {
	native   nativeDriver
	opMu     sync.Mutex
	closeMu  sync.Mutex
	abortMu  sync.Mutex
	stateMu  sync.Mutex
	handle   nativeHandle
	closing  bool
	inFlight bool
	device   nfc.DeviceInfo
	card     *nfc.CardInfo
}

// Open initializes libnfc, opens the exact connstring, and initializes the
// device in initiator mode. Empty or NUL-containing connstrings are rejected.
func (r *Reader) Open(ctx context.Context, connString string) error {
	if err := contextError(ctx, "open"); err != nil {
		return err
	}
	if connString == "" || strings.IndexByte(connString, 0) >= 0 {
		return nfc.NewError("open", nfc.CodeInvalidArgument, "connstring must be non-empty and contain no NUL byte", nil)
	}

	r.opMu.Lock()
	defer r.opMu.Unlock()

	r.stateMu.Lock()
	if r.closing {
		r.stateMu.Unlock()
		return nfc.NewError("open", nfc.CodeBusy, "reader is closing", nil)
	}
	if r.handle != nil {
		r.stateMu.Unlock()
		return nfc.NewError("open", nfc.CodeBusy, "reader is already open", nil)
	}
	r.stateMu.Unlock()

	handle, result := r.native.open(connString)
	if err := result.err("open"); err != nil {
		if errors.Is(err, nfc.ErrDeviceDisconnected) {
			if permissionErr := connStringPermissionError(connString); permissionErr != nil {
				return permissionErr
			}
		}
		return err
	}
	if err := contextError(ctx, "open"); err != nil {
		_ = r.native.close(handle)
		return err
	}

	r.stateMu.Lock()
	if r.closing {
		r.stateMu.Unlock()
		_ = r.native.close(handle)
		return nfc.NewError("open", nfc.CodeCanceled, "reader was closed while opening", nil)
	}
	r.handle = handle
	r.device = nfc.DeviceInfo{Name: connString, ConnString: connString}
	r.card = nil
	if name, nameResult := r.native.deviceName(handle); nameResult.code == nativeOK && name != "" {
		r.device.Name = name
	}
	r.stateMu.Unlock()
	return nil
}

// DeviceInfo returns a copy of the selected connstring and the friendly name
// libnfc exposes after the device has been opened.
func (r *Reader) DeviceInfo() nfc.DeviceInfo {
	r.stateMu.Lock()
	defer r.stateMu.Unlock()
	return r.device
}

// Close aborts any in-flight command, waits for it to return, and releases the
// device and context. It is safe to call repeatedly.
func (r *Reader) Close() error {
	r.closeMu.Lock()
	defer r.closeMu.Unlock()

	r.stateMu.Lock()
	r.closing = true
	handle := r.handle
	inFlight := r.inFlight
	r.stateMu.Unlock()
	if handle != nil && inFlight {
		r.abort(handle)
	}

	r.opMu.Lock()
	r.stateMu.Lock()
	handle = r.handle
	r.handle = nil
	r.device = nfc.DeviceInfo{}
	r.card = nil
	r.inFlight = false
	r.stateMu.Unlock()

	result := nativeResult{code: nativeOK}
	if handle != nil {
		result = r.native.close(handle)
	}
	r.opMu.Unlock()

	r.stateMu.Lock()
	r.closing = false
	r.stateMu.Unlock()
	return result.err("close")
}

// CardInfo selects one ISO/IEC 14443A target and returns copied UID, ATQA and
// SAK values.
func (r *Reader) CardInfo(ctx context.Context) (nfc.CardInfo, error) {
	handle, finish, err := r.beginOperation(ctx, "card info")
	if err != nil {
		return nfc.CardInfo{}, err
	}
	defer finish()
	card, result := r.native.cardInfo(handle)
	if err := operationError(ctx, "card info", result); err != nil {
		r.clearSelectedCard()
		return nfc.CardInfo{}, err
	}
	if length := len(card.UID); length != 4 && length != 7 && length != nfc.MaxUIDLength {
		r.clearSelectedCard()
		return nfc.CardInfo{}, nfc.NewError("card info", nfc.CodeInternal, "libnfc returned an invalid ISO14443A UID length", nil)
	}
	selected := card.Clone()
	r.stateMu.Lock()
	r.card = &selected
	r.stateMu.Unlock()
	return card.Clone(), nil
}

// Authenticate selects Key A or Key B for the sector containing block.
func (r *Reader) Authenticate(ctx context.Context, block byte, keyType nfc.KeyType, key nfc.Key) error {
	command, valid := authenticationCommand(keyType)
	if !valid {
		return nfc.NewError("authenticate", nfc.CodeInvalidArgument, "unknown key type", nil)
	}
	handle, finish, err := r.beginOperation(ctx, "authenticate")
	if err != nil {
		return err
	}
	defer finish()
	if _, err := r.selectedLayoutForBlock("authenticate", block); err != nil {
		return err
	}
	result := r.native.authenticate(handle, block, command, key)
	err = operationError(ctx, "authenticate", result)
	r.invalidateSelectedCardOn(err)
	return err
}

// ReadBlock reads one authenticated 16-byte MIFARE Classic block.
func (r *Reader) ReadBlock(ctx context.Context, block byte) ([nfc.BlockSize]byte, error) {
	handle, finish, err := r.beginOperation(ctx, "read block")
	if err != nil {
		return [nfc.BlockSize]byte{}, err
	}
	defer finish()
	if _, err := r.selectedLayoutForBlock("read block", block); err != nil {
		return [nfc.BlockSize]byte{}, err
	}
	data, result := r.native.readBlock(handle, block)
	if err := operationError(ctx, "read block", result); err != nil {
		r.invalidateSelectedCardOn(err)
		return [nfc.BlockSize]byte{}, err
	}
	return data, nil
}

// WriteBlock writes one ordinary data block and verifies it by immediate
// readback. Manufacturer and sector trailer blocks require separate protected
// workflows and are rejected here.
func (r *Reader) WriteBlock(ctx context.Context, block byte, data [nfc.BlockSize]byte) error {
	if block == 0 {
		return nfc.NewError("write block", nfc.CodeInvalidArgument, "ordinary writes to manufacturer block 0 are forbidden", nil)
	}
	handle, finish, err := r.beginOperation(ctx, "write block")
	if err != nil {
		return err
	}
	defer finish()
	layout, err := r.selectedLayoutForBlock("write block", block)
	if err != nil {
		return err
	}
	isTrailer, _ := layout.IsTrailer(int(block))
	if isTrailer {
		return nfc.NewError("write block", nfc.CodeInvalidArgument, "sector trailer writes require an explicit protected workflow", nil)
	}
	result := r.native.writeBlock(handle, block, data)
	// Once the native write reports success, a late context cancellation must
	// not create a Go-side gap before verification. The cancellation watcher
	// can still abort a blocked native read, and Close can still abort directly.
	if err := result.err("write block"); err != nil {
		r.invalidateSelectedCardOn(err)
		return err
	}
	actual, result := r.native.readBlock(handle, block)
	if err := result.err("verify block"); err != nil {
		r.invalidateSelectedCardOn(err)
		return err
	}
	if actual != data {
		return nfc.NewError("verify block", nfc.CodeVerificationFailed, "written block does not match its immediate readback", nil)
	}
	return nil
}

// WriteManufacturerBlock sends one authenticated ordinary MIFARE write to
// block 0. It intentionally performs no same-session readback because changing
// the UID invalidates the selected target identity. The protected UID workflow
// must reselect and verify the card before it reports success.
func (r *Reader) WriteManufacturerBlock(ctx context.Context, data [nfc.BlockSize]byte) error {
	handle, finish, err := r.beginOperation(ctx, "write manufacturer block")
	if err != nil {
		return err
	}
	defer finish()
	if _, err := r.selectedLayoutForBlock("write manufacturer block", 0); err != nil {
		return err
	}
	result := r.native.writeManufacturerBlock(handle, data)
	err = result.err("write manufacturer block")
	r.invalidateSelectedCardOn(err)
	if err == nil {
		r.clearSelectedCard()
	}
	return err
}

// WriteSectorTrailer performs only the native 16-byte trailer write. The
// protected restore workflow is responsible for access-bit validation,
// identity checks, authentication with the current key, and verification with
// the replacement keys. Keeping this separate preserves the ordinary write
// API's block-0 and trailer protections.
func (r *Reader) WriteSectorTrailer(ctx context.Context, block byte, data [nfc.BlockSize]byte) error {
	handle, finish, err := r.beginOperation(ctx, "write sector trailer")
	if err != nil {
		return err
	}
	defer finish()
	layout, err := r.selectedLayoutForBlock("write sector trailer", block)
	if err != nil {
		return err
	}
	isTrailer, _ := layout.IsTrailer(int(block))
	if !isTrailer {
		return nfc.NewError("write sector trailer", nfc.CodeInvalidArgument, "block is not a sector trailer", nil)
	}
	result := r.native.writeBlock(handle, block, data)
	err = result.err("write sector trailer")
	r.invalidateSelectedCardOn(err)
	return err
}

var _ nfc.ClassicTrailerWriter = (*Reader)(nil)

func (r *Reader) selectedLayoutForBlock(op string, block byte) (mifare.Layout, error) {
	r.stateMu.Lock()
	var card *nfc.CardInfo
	if r.card != nil {
		clone := r.card.Clone()
		card = &clone
	}
	r.stateMu.Unlock()
	if card == nil {
		return 0, nfc.NewError(op, nfc.CodeNoCard, "select a card before a MIFARE Classic operation", nil)
	}

	var layout mifare.Layout
	switch nfc.InferCardType(*card) {
	case nfc.CardTypeMIFAREClassic1K:
		layout = mifare.Classic1K
	case nfc.CardTypeMIFAREClassic4K:
		layout = mifare.Classic4K
	default:
		return 0, nfc.NewError(op, nfc.CodeUnsupported, "selected card is not a supported MIFARE Classic 1K/4K card", nil)
	}
	blockCount, _ := layout.BlockCount()
	if int(block) >= blockCount {
		return 0, nfc.NewError(op, nfc.CodeInvalidArgument, "block is outside the selected card capacity", nil)
	}
	return layout, nil
}

func (r *Reader) clearSelectedCard() {
	r.stateMu.Lock()
	r.card = nil
	r.stateMu.Unlock()
}

func (r *Reader) invalidateSelectedCardOn(err error) {
	if err == nil || errors.Is(err, nfc.ErrAuthenticationFailed) ||
		errors.Is(err, nfc.ErrNotAuthenticated) || errors.Is(err, nfc.ErrInvalidArgument) ||
		errors.Is(err, nfc.ErrUnsupported) || errors.Is(err, nfc.ErrVerificationFailed) {
		return
	}
	r.clearSelectedCard()
}

func (r *Reader) beginOperation(ctx context.Context, op string) (nativeHandle, func(), error) {
	if err := contextError(ctx, op); err != nil {
		return nil, nil, err
	}
	r.opMu.Lock()
	r.stateMu.Lock()
	if r.closing {
		r.stateMu.Unlock()
		r.opMu.Unlock()
		return nil, nil, nfc.NewError(op, nfc.CodeBusy, "reader is closing", nil)
	}
	handle := r.handle
	if handle != nil {
		r.inFlight = true
	}
	r.stateMu.Unlock()
	if handle == nil {
		r.opMu.Unlock()
		return nil, nil, nfc.NewError(op, nfc.CodeNotOpen, "", nil)
	}

	stopWatching := r.watchCancellation(ctx, handle)
	finish := func() {
		stopWatching()
		r.stateMu.Lock()
		r.inFlight = false
		r.stateMu.Unlock()
		r.opMu.Unlock()
	}
	return handle, finish, nil
}

func (r *Reader) watchCancellation(ctx context.Context, handle nativeHandle) func() {
	if ctx.Done() == nil {
		return func() {}
	}
	done := make(chan struct{})
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			r.abort(handle)
		case <-done:
		}
	}()
	return func() {
		close(done)
		<-watcherDone
	}
}

func (r *Reader) abort(handle nativeHandle) {
	r.abortMu.Lock()
	defer r.abortMu.Unlock()
	_ = r.native.abort(handle)
}

func contextError(ctx context.Context, op string) error {
	if ctx == nil {
		return nfc.NewError(op, nfc.CodeInvalidArgument, "nil context", nil)
	}
	if err := ctx.Err(); err != nil {
		code := nfc.CodeCanceled
		if err == context.DeadlineExceeded {
			code = nfc.CodeTimeout
		}
		return nfc.NewError(op, code, "", err)
	}
	return nil
}

func operationError(ctx context.Context, op string, result nativeResult) error {
	if err := contextError(ctx, op); err != nil {
		return err
	}
	return result.err(op)
}

var (
	_ nfc.DeviceEnumerator = (*Backend)(nil)
	_ nfc.Reader           = (*Reader)(nil)
	_ nfc.DeviceDescriber  = (*Reader)(nil)
)

// requireSelectedCard reports ErrNoCard unless a card is currently selected, so
// raw frames can never be sprayed at an unknown target.
func (r *Reader) requireSelectedCard(op string) error {
	r.stateMu.Lock()
	selected := r.card != nil
	r.stateMu.Unlock()
	if !selected {
		return nfc.NewError(op, nfc.CodeNoCard, "no card is selected yet", nil)
	}
	return nil
}

// TransceiveRaw sends an ISO14443-A frame with CRC and easy framing disabled.
// It is the primitive a Crypto1 dialogue starts from: the caller appends its own
// CRC and reads the raw answer, including the plain tag nonce.
func (r *Reader) TransceiveRaw(ctx context.Context, data []byte) ([]byte, error) {
	handle, finish, err := r.beginOperation(ctx, "raw transceive")
	if err != nil {
		return nil, err
	}
	defer finish()
	if err := r.requireSelectedCard("raw transceive"); err != nil {
		return nil, err
	}
	response, result := r.native.transceiveRaw(handle, data, 0)
	if err := operationError(ctx, "raw transceive", result); err != nil {
		r.invalidateSelectedCardOn(err)
		return nil, err
	}
	// The card stays physically selected: a raw dialogue is a multi-frame
	// conversation and re-selecting between frames would change the nonces it is
	// trying to observe. Authentication state lives in the native handle, so
	// ReadBlock still refuses to run until Authenticate is called again.
	return response, nil
}

// TransceiveBits sends a frame with caller-supplied parity bits and returns the
// response with the card's parity. The wrong-parity trick that static-nonce
// attacks depend on lives here.
func (r *Reader) TransceiveBits(ctx context.Context, frame nfc.BitFrame) (nfc.BitFrame, error) {
	handle, finish, err := r.beginOperation(ctx, "bit transceive")
	if err != nil {
		return nfc.BitFrame{}, err
	}
	defer finish()
	if err := r.requireSelectedCard("bit transceive"); err != nil {
		return nfc.BitFrame{}, err
	}
	response, result := r.native.transceiveBits(handle, frame, 0)
	if err := operationError(ctx, "bit transceive", result); err != nil {
		r.invalidateSelectedCardOn(err)
		return nfc.BitFrame{}, err
	}
	return response, nil
}

// TargetInit puts the reader into ISO14443-A target mode with the given UID, so a
// real reader can select and authenticate against it. The local card view is
// cleared: after this call the device is no longer an initiator.
func (r *Reader) TargetInit(ctx context.Context, uid []byte, timeout time.Duration) error {
	handle, finish, err := r.beginOperation(ctx, "target init")
	if err != nil {
		return err
	}
	defer finish()
	result := r.native.targetInit(handle, uid, int(timeout/time.Millisecond))
	return operationError(ctx, "target init", result)
}

// TargetReceive reads one frame the reader sent to the emulated card.
func (r *Reader) TargetReceive(ctx context.Context, timeout time.Duration) ([]byte, error) {
	handle, finish, err := r.beginOperation(ctx, "target receive")
	if err != nil {
		return nil, err
	}
	defer finish()
	data, result := r.native.targetReceive(handle, int(timeout/time.Millisecond))
	if err := operationError(ctx, "target receive", result); err != nil {
		return nil, err
	}
	return data, nil
}

// TargetSend writes one frame as the emulated card.
func (r *Reader) TargetSend(ctx context.Context, data []byte, timeout time.Duration) error {
	handle, finish, err := r.beginOperation(ctx, "target send")
	if err != nil {
		return err
	}
	defer finish()
	result := r.native.targetSend(handle, data, int(timeout/time.Millisecond))
	return operationError(ctx, "target send", result)
}
