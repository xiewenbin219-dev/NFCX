package workflow

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// ErrNonceProbeUnsupported reports a reader backend that cannot exchange raw
// Crypto1 frames. It is not a failure: callers simply continue with the attacks
// they can run.
var ErrNonceProbeUnsupported = errors.New("reader cannot exchange raw Crypto1 frames")

// ReaderProvider hands out the connected reader for one operation, the same way
// the other attack services borrow it.
type ReaderProvider interface {
	WithReader(context.Context, func(context.Context, nfc.Reader) error) error
}

// NonceProbeRequest describes one probe run.
type NonceProbeRequest struct {
	Key     nfc.Key
	KeyType nfc.KeyType
	// Block is any block of the sector whose key is known.
	Block   byte
	Samples int
	Timeout time.Duration
}

// NonceProbeService answers one question: can this card be nested at all?
//
// It asks it the way PCR532 does — by measuring how far the tag's PRNG advances
// between two authentications. A distance far outside mfoc's tolerance means the
// nested step is wasted time, and the flow should go straight to Hardnested or to
// dictionary work instead of burning minutes on probes that cannot succeed.
type NonceProbeService struct {
	readers ReaderProvider
}

// NewNonceProbeService returns a probe service bound to a reader provider.
func NewNonceProbeService(readers ReaderProvider) *NonceProbeService {
	return &NonceProbeService{readers: readers}
}

// Probe runs the dialogue and returns the distances.
func (s *NonceProbeService) Probe(ctx context.Context, request NonceProbeRequest) (attack.NonceProbeResult, error) {
	if s == nil || s.readers == nil {
		return attack.NonceProbeResult{}, ErrNonceProbeUnsupported
	}
	samples := request.Samples
	if samples <= 0 {
		samples = 3
	}
	timeout := request.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}

	var result attack.NonceProbeResult
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	err := s.readers.WithReader(probeCtx, func(ctx context.Context, reader nfc.Reader) error {
		raw, ok := reader.(nfc.RawTransceiver)
		if !ok {
			return ErrNonceProbeUnsupported
		}
		cards, ok := reader.(attack.CardInfoSource)
		if !ok {
			return ErrNonceProbeUnsupported
		}
		probe := attack.NewNonceProbe(raw, cards)
		var probeErr error
		result, probeErr = probe.Run(ctx, attack.NonceProbeConfig{
			Key:          request.Key,
			KeyType:      request.KeyType,
			ExploitBlock: request.Block,
			Samples:      samples,
		})
		return probeErr
	})
	return result, err
}

// NestedFeasible reports whether the measured distances leave nested usable.
func NestedFeasible(result attack.NonceProbeResult) bool {
	if result.Attempts == 0 {
		return true // no measurement, no reason to block the flow
	}
	if result.Static {
		return false
	}
	for _, sample := range result.Samples {
		if sample.Distance > attack.NestedWindow {
			return false
		}
	}
	return true
}

// describeProbe formats the verdict for the GUI console.
func describeProbe(result attack.NonceProbeResult) string {
	return fmt.Sprintf("nonce 探测：%d 次采样，距离中位数 %d，最大 %d", result.Attempts, result.Median, worstProbeDistance(result))
}

func worstProbeDistance(result attack.NonceProbeResult) int {
	worst := 0
	for _, sample := range result.Samples {
		if sample.Distance > worst {
			worst = sample.Distance
		}
	}
	return worst
}
