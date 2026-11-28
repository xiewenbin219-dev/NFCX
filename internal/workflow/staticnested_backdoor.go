package workflow

import (
	"context"
	"errors"
	"fmt"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// StaticNestedBackdoorService handles the third-generation card case: the nonce
// the tag returns inside a nested session never changes, so one captured trace is
// enough for the backdoored-nested solver to enumerate candidates.
//
// Candidate counts are in the tens of thousands, so verification stops after a
// configurable number of them; the count that was actually tried is reported, and
// nothing is stored unless the card itself accepted the key.
type StaticNestedBackdoorService struct {
	devices ReaderExecutor
	store   *keys.Store
	engine  StaticNestedBackdoorEngineFactory
	// VerifyLimit caps how many candidates are authenticated against the card.
	// Zero means DefaultBackdoorVerifyLimit.
	VerifyLimit int
}

// StaticNestedBackdoorEngineFactory builds the backdoored-nested engine.
type StaticNestedBackdoorEngineFactory func(invocation attack.StaticNested1Invocation) attack.AttackEngine

// DefaultBackdoorVerifyLimit bounds verification time. Each candidate costs one
// authentication per slot, so 2000 candidates is roughly one minute on a PN532.
const DefaultBackdoorVerifyLimit = 2000

// NewStaticNestedBackdoorService wires the solver and the verification reader.
func NewStaticNestedBackdoorService(devices ReaderExecutor, store *keys.Store, engine StaticNestedBackdoorEngineFactory) *StaticNestedBackdoorService {
	return &StaticNestedBackdoorService{devices: devices, store: store, engine: engine}
}

// Solve runs the solver on the captured trace and verifies what it returns.
func (s *StaticNestedBackdoorService) Solve(ctx context.Context, request StaticNestedAutoRequest, collected StaticNestedAutoResult, emit func(attack.AttackEvent)) (StaticNestedAutoResult, error) {
	result := collected
	if s == nil || s.devices == nil || s.engine == nil {
		result.Message = "backdoored-nested 求解器未配置"
		return result, errors.New("backdoored nested service is not configured")
	}
	if len(result.Probes) == 0 || len(result.Probes[0].Samples) == 0 {
		result.Message = "没有可用的采样"
		return result, errors.New("no captured sample")
	}

	// The clear nonce is what Crypto1 was fed; the encrypted one is what the tag
	// put on the wire, and that pair is exactly the solver's input.
	sample := result.Probes[0].Samples[0]
	invocation := attack.StaticNested1Invocation{
		Card:           request.Card.Clone(),
		Sector:         byte(request.Sector),
		Nonce:          sample.Next,
		EncryptedNonce: sample.EncryptedNonce,
		Parity:         sample.EncryptedParity,
	}
	engine := s.engine(invocation)
	if engine == nil {
		result.Message = "backdoored-nested 求解器未配置"
		return result, errors.New("backdoored nested engine is not configured")
	}
	run, err := engine.Run(ctx, attack.AttackRequest{}, emit)
	if err != nil {
		result.Message = "backdoored-nested 求解失败：" + err.Error()
		return result, err
	}
	result.Candidates = run.Keys

	limit := s.VerifyLimit
	if limit <= 0 {
		limit = DefaultBackdoorVerifyLimit
	}
	verified, tried, err := s.verify(ctx, request, run.Keys, limit)
	result.Verified = verified
	if err != nil {
		result.Message = fmt.Sprintf("候选 %d 个，验证过程中出错（已试 %d）：%v", len(run.Keys), tried, err)
		return result, err
	}
	if len(verified) == 0 {
		result.Message = fmt.Sprintf("候选 %d 个，已用真卡验证前 %d 个，未命中", len(run.Keys), tried)
		return result, nil
	}
	result.Message = fmt.Sprintf("静态加密 nonce 卡：候选 %d 个，验证前 %d 个后恢复 %d 把密钥", len(run.Keys), tried, len(verified))
	return result, nil
}

// verify authenticates candidates until one works or the limit is reached.
func (s *StaticNestedBackdoorService) verify(ctx context.Context, request StaticNestedAutoRequest, candidates []nfc.Key, limit int) ([]nfc.Key, int, error) {
	layout, err := layoutForCard(request.Card)
	if err != nil {
		return nil, 0, err
	}
	trailer, err := layout.TrailerBlock(request.Sector)
	if err != nil {
		return nil, 0, err
	}
	cardID := keys.CardID(request.Card)
	var verified []nfc.Key
	tried := 0
	verifyErr := s.devices.WithReader(ctx, func(ctx context.Context, reader nfc.Reader) error {
		for _, key := range candidates {
			if tried >= limit {
				break
			}
			tried++
			if authErr := reader.Authenticate(ctx, byte(trailer), request.KeyType, key); authErr != nil {
				continue
			}
			verified = append(verified, key)
			if s.store != nil {
				if record, _, addErr := s.store.Add(key, keys.SourceAttackEngine); addErr == nil {
					_ = s.store.Verify(cardID, request.Sector, request.KeyType, record.ID)
				}
			}
			break // one working key is enough for this sector/key type
		}
		return nil
	})
	return verified, tried, verifyErr
}
