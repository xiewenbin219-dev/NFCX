package workflow

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// CardTrace is one authentication a real reader performed against the emulated
// card: everything mfkey32 needs to recover the key the reader used.
type CardTrace struct {
	UID         uint32
	Nonce       uint32
	NrEncrypted uint32
	ArEncrypted uint32
	Block       byte
	KeyType     nfc.KeyType
}

// TraceRequest describes one emulation run.
type TraceRequest struct {
	// UID is the card identity to present. It must match the card the reader
	// expects, otherwise the reader will not authenticate at all.
	UID []byte
	// Wanted is how many complete authentications to capture.
	Wanted int
	// Timeout bounds the whole run.
	Timeout time.Duration
	// PerRead bounds a single frame exchange.
	PerRead time.Duration
}

// TraceResult reports what was captured.
type TraceResult struct {
	Traces  []CardTrace
	Message string
}

// TargetCaptureService emulates a MIFARE Classic card so a real reader will
// authenticate against it, and records each authentication.
//
// This is the missing half of the attack story: on the reader side a keystream is
// only visible for keys we already hold, while the card side sees the reader's
// encrypted nonce directly. PCR532 does the same thing with its EmulateTools.
type TargetCaptureService struct {
	readers ReaderExecutor
	// NewNonce yields the tag nonce we present. It is a field so tests can pin it.
	NewNonce func() uint32
}

// NewTargetCaptureService wires the capture service to a reader provider.
func NewTargetCaptureService(readers ReaderExecutor) *TargetCaptureService {
	return &TargetCaptureService{readers: readers, NewNonce: randomNonce}
}

// Capture emulates a card and records the readers that authenticate against it.
func (s *TargetCaptureService) Capture(ctx context.Context, request TraceRequest) (TraceResult, error) {
	result := TraceResult{}
	if s == nil || s.readers == nil {
		return result, errors.New("target capture service is not configured")
	}
	if len(request.UID) != 4 {
		return result, fmt.Errorf("target capture needs a 4 byte UID, got %d bytes", len(request.UID))
	}
	wanted := request.Wanted
	if wanted <= 0 {
		wanted = 1
	}
	perRead := request.PerRead
	if perRead <= 0 {
		perRead = 5 * time.Second
	}
	timeout := request.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	err := s.readers.WithReader(runCtx, func(ctx context.Context, reader nfc.Reader) error {
		target, ok := reader.(nfc.TargetCard)
		if !ok {
			return errors.New("reader cannot emulate a card (target mode unavailable)")
		}
		if err := target.TargetInit(ctx, request.UID, perRead); err != nil {
			if errors.Is(err, nfc.ErrTimeout) {
				// The card was emulated for the whole window and no reader came.
				result.Message = "仿真期间没有读卡器发起认证（target 模式已生效，等待超时）"
				return nil
			}
			return err
		}
		for len(result.Traces) < wanted {
			if err := ctx.Err(); err != nil {
				return err
			}
			trace, err := s.oneAuthentication(ctx, target, request.UID, perRead)
			if err != nil {
				if errors.Is(err, nfc.ErrTimeout) || errors.Is(err, context.DeadlineExceeded) {
					return nil // nobody came, keep what we have
				}
				return err
			}
			result.Traces = append(result.Traces, trace)
		}
		return nil
	})
	if err != nil {
		result.Message = "仿真抓取失败：" + err.Error()
		return result, err
	}
	if len(result.Traces) == 0 {
		result.Message = "仿真期间没有读卡器发起认证"
		return result, nil
	}
	result.Message = fmt.Sprintf("抓到 %d 次完整认证", len(result.Traces))
	return result, nil
}

// oneAuthentication drives the card side of a MIFARE Classic authentication.
func (s *TargetCaptureService) oneAuthentication(ctx context.Context, target nfc.TargetCard, uid []byte, perRead time.Duration) (CardTrace, error) {
	frame, err := target.TargetReceive(ctx, perRead)
	if err != nil {
		return CardTrace{}, err
	}
	if len(frame) < 2 || (frame[0] != 0x60 && frame[0] != 0x61) {
		// Not an authentication; keep listening on the caller's loop.
		return CardTrace{}, nfc.ErrTimeout
	}
	keyType := nfc.KeyTypeA
	if frame[0] == 0x61 {
		keyType = nfc.KeyTypeB
	}
	nonce := s.NewNonce()
	answer := make([]byte, 4)
	binary.BigEndian.PutUint32(answer, nonce)
	if err := target.TargetSend(ctx, answer, perRead); err != nil {
		return CardTrace{}, err
	}
	challenge, err := target.TargetReceive(ctx, perRead)
	if err != nil {
		return CardTrace{}, err
	}
	if len(challenge) < 8 {
		return CardTrace{}, fmt.Errorf("reader challenge has %d bytes, expected 8", len(challenge))
	}
	return CardTrace{
		UID:         binary.BigEndian.Uint32(uid),
		Nonce:       nonce,
		NrEncrypted: binary.BigEndian.Uint32(challenge[0:4]),
		ArEncrypted: binary.BigEndian.Uint32(challenge[4:8]),
		Block:       frame[1],
		KeyType:     keyType,
	}, nil
}

// TraceArgument renders the trace in the "k=v" form mfkey32 parses.
func (t CardTrace) TraceArgument() string {
	return fmt.Sprintf("uid=%08x nt=%08x nr=%08x ar=%08x", t.UID, t.Nonce, t.NrEncrypted, t.ArEncrypted)
}

func randomNonce() uint32 {
	// A tag nonce only has to be unpredictable to the reader; the PRNG step the
	// real card uses is irrelevant here because we are the card.
	now := time.Now().UnixNano()
	value := uint32(now) ^ uint32(now>>32)
	if value == 0 {
		value = 0x608ac3a1
	}
	return value
}

var _ = attack.Mfkey32Trace{}
