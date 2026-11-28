package workflow

import (
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/BennyThink/NFCX/internal/nfc"
)

// fakeTarget plays a reader: it sends an authentication command, expects the
// nonce, then sends the encrypted challenge.
type fakeTarget struct {
	uid          []byte
	steps        []step
	sent         [][]byte
	authenticate bool
}

type step struct {
	receive []byte
	err     error
}

func (f *fakeTarget) TargetInit(context.Context, []byte, time.Duration) error { return nil }

func (f *fakeTarget) TargetReceive(context.Context, time.Duration) ([]byte, error) {
	if len(f.steps) == 0 {
		return nil, nfc.ErrTimeout
	}
	next := f.steps[0]
	f.steps = f.steps[1:]
	return next.receive, next.err
}

func (f *fakeTarget) TargetSend(_ context.Context, data []byte, _ time.Duration) error {
	f.sent = append(f.sent, append([]byte(nil), data...))
	return nil
}

type targetReader struct {
	raw    nfc.RawTransceiver
	card   nfc.CardInfo
	target nfc.TargetCard
}

func (r targetReader) Open(context.Context, string) error { return nil }
func (r targetReader) Close() error                       { return nil }
func (r targetReader) CardInfo(context.Context) (nfc.CardInfo, error) {
	return r.card, nil
}
func (r targetReader) Authenticate(context.Context, byte, nfc.KeyType, nfc.Key) error { return nil }
func (r targetReader) ReadBlock(context.Context, byte) ([nfc.BlockSize]byte, error) {
	return [nfc.BlockSize]byte{}, nil
}
func (r targetReader) WriteBlock(context.Context, byte, [nfc.BlockSize]byte) error { return nil }
func (r targetReader) TransceiveRaw(context.Context, []byte) ([]byte, error)       { return nil, nil }
func (r targetReader) TransceiveBits(_ context.Context, frame nfc.BitFrame) (nfc.BitFrame, error) {
	return nfc.BitFrame{}, nil
}
func (r targetReader) TargetInit(ctx context.Context, uid []byte, timeout time.Duration) error {
	return r.target.TargetInit(ctx, uid, timeout)
}
func (r targetReader) TargetReceive(ctx context.Context, timeout time.Duration) ([]byte, error) {
	return r.target.TargetReceive(ctx, timeout)
}
func (r targetReader) TargetSend(ctx context.Context, data []byte, timeout time.Duration) error {
	return r.target.TargetSend(ctx, data, timeout)
}

type singleReader struct{ reader nfc.Reader }

func (s singleReader) WithReader(ctx context.Context, operation func(context.Context, nfc.Reader) error) error {
	return operation(ctx, s.reader)
}

func TestTargetCaptureRecordsOneAuthentication(t *testing.T) {
	challenge := make([]byte, 8)
	binary.BigEndian.PutUint32(challenge[0:4], 0x11223344) // nr_enc
	binary.BigEndian.PutUint32(challenge[4:8], 0xaabbccdd) // ar_enc
	auth := []byte{0x60, 0x07, 0x4a, 0x0f}

	target := &fakeTarget{steps: []step{{receive: auth}, {receive: challenge}}}
	service := NewTargetCaptureService(singleReader{reader: targetReader{
		card:   nfc.CardInfo{UID: []byte{0x60, 0x8a, 0xc3, 0xa1}},
		target: target,
	}})
	service.NewNonce = func() uint32 { return 0xdeadbeef }

	result, err := service.Capture(context.Background(), TraceRequest{
		UID: []byte{0x60, 0x8a, 0xc3, 0xa1}, Wanted: 1, Timeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("Capture() error = %v", err)
	}
	if len(result.Traces) != 1 {
		t.Fatalf("traces = %d; want 1", len(result.Traces))
	}
	trace := result.Traces[0]
	if trace.Nonce != 0xdeadbeef {
		t.Fatalf("nonce = %08x; want deadbeef", trace.Nonce)
	}
	if trace.NrEncrypted != 0x11223344 || trace.ArEncrypted != 0xaabbccdd {
		t.Fatalf("challenge not recorded: %+v", trace)
	}
	if trace.Block != 0x07 || trace.KeyType != nfc.KeyTypeA {
		t.Fatalf("block/keytype = %02x/%v", trace.Block, trace.KeyType)
	}
	if len(target.sent) != 1 || binary.BigEndian.Uint32(target.sent[0]) != 0xdeadbeef {
		t.Fatalf("card did not answer with its nonce: %x", target.sent)
	}
	if trace.TraceArgument() != "uid=608ac3a1 nt=deadbeef nr=11223344 ar=aabbccdd" {
		t.Fatalf("trace argument = %q", trace.TraceArgument())
	}
}

func TestTargetCaptureReportsNobodyAuthenticating(t *testing.T) {
	target := &fakeTarget{steps: nil}
	service := NewTargetCaptureService(singleReader{reader: targetReader{
		card:   nfc.CardInfo{UID: []byte{1, 2, 3, 4}},
		target: target,
	}})
	result, err := service.Capture(context.Background(), TraceRequest{
		UID: []byte{1, 2, 3, 4}, Wanted: 1, Timeout: time.Second,
	})
	if err != nil {
		t.Fatalf("Capture() error = %v", err)
	}
	if len(result.Traces) != 0 {
		t.Fatalf("traces = %d; want 0", len(result.Traces))
	}
	if result.Message == "" {
		t.Fatal("an empty capture must explain itself")
	}
}
