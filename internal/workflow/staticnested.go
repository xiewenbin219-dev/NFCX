package workflow

import (
	"context"
	"errors"
	"fmt"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// StaticNestedRequest carries captured nonce material for one card.
type StaticNestedRequest struct {
	Card    nfc.CardInfo
	Pairs   []attack.StaticNestedPair
	Sector  int
	KeyType nfc.KeyType
}

// StaticNestedResult reports what the offline solver produced and which
// candidate actually authenticated against the card.
type StaticNestedResult struct {
	Card       nfc.CardInfo
	Candidates []nfc.Key
	Verified   []nfc.Key
	Attempted  int
}

// StaticNestedService runs the offline static-nonce solver and then proves each
// candidate by authenticating it against the physical card. A key is only
// reported as recovered after that read-back, so a solver false positive can
// never reach the key store.
type StaticNestedService struct {
	devices ReaderExecutor
	keys    *keys.Store
	factory StaticNestedEngineFactory
}

// StaticNestedEngineFactory builds a solver bound to one card and nonce set,
// mirroring the other attack services.
type StaticNestedEngineFactory func(invocation attack.StaticNestedInvocation) attack.AttackEngine

// NewStaticNestedService wires the solver factory and the verification reader.
func NewStaticNestedService(devices ReaderExecutor, store *keys.Store, factory StaticNestedEngineFactory) *StaticNestedService {
	return &StaticNestedService{devices: devices, keys: store, factory: factory}
}

// Recover solves and verifies in one pass.
func (s *StaticNestedService) Recover(ctx context.Context, request StaticNestedRequest, emit func(attack.AttackEvent)) (StaticNestedResult, error) {
	result := StaticNestedResult{Card: request.Card.Clone()}
	if s == nil || s.devices == nil || s.keys == nil || s.factory == nil {
		return result, errors.New("static nested service is not configured")
	}
	if len(request.Pairs) != 2 {
		return result, fmt.Errorf("%w: two nonce pairs are required", attack.ErrStaticNestedInput)
	}
	layout, err := layoutForCard(request.Card)
	if err != nil {
		return result, err
	}
	block, err := layout.FirstBlock(request.Sector)
	if err != nil {
		return result, err
	}
	engine := s.factory(attack.StaticNestedInvocation{Card: request.Card, Pairs: request.Pairs})
	if engine == nil {
		return result, errors.New("static nested engine is not configured")
	}
	run, err := engine.Run(ctx, attack.AttackRequest{Timeout: 0}, emit)
	if err != nil {
		return result, err
	}
	result.Candidates = append([]nfc.Key(nil), run.Keys...)
	if len(result.Candidates) == 0 {
		return result, errors.New("static nested solver produced no candidates")
	}
	cardID := keys.CardID(request.Card)
	err = s.devices.WithReader(ctx, func(operationCtx context.Context, reader nfc.Reader) error {
		if err := selectExpectedCard(operationCtx, reader, request.Card); err != nil {
			return err
		}
		for _, candidate := range result.Candidates {
			if err := operationCtx.Err(); err != nil {
				return err
			}
			result.Attempted++
			if authErr := reader.Authenticate(operationCtx, byte(block), request.KeyType, candidate); authErr != nil {
				if errors.Is(authErr, nfc.ErrAuthenticationFailed) {
					continue
				}
				return authErr
			}
			record, _, err := s.keys.Add(candidate, keys.SourceAttackEngine)
			if err != nil {
				return err
			}
			if err := s.keys.Verify(cardID, request.Sector, request.KeyType, record.ID); err != nil {
				return err
			}
			result.Verified = append(result.Verified, candidate)
			break
		}
		return nil
	})
	return result, err
}
