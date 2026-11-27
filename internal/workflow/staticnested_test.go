package workflow_test

import (
	"context"
	"testing"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/mock"
	"github.com/BennyThink/NFCX/internal/workflow"
)

// fakeSolver stands in for the offline engine: it returns the supplied keys.
type fakeSolver struct {
	keys []nfc.Key
	ran  int
	last attack.StaticNestedInvocation
	fail error
}

func (f *fakeSolver) Name() string                    { return "staticnested_2nt" }
func (f *fakeSolver) Available(context.Context) error { return f.fail }
func (f *fakeSolver) Run(context.Context, attack.AttackRequest, func(attack.AttackEvent)) (attack.AttackResult, error) {
	f.ran++
	if f.fail != nil {
		return attack.AttackResult{}, f.fail
	}
	return attack.AttackResult{Keys: f.keys, Validated: true}, nil
}

func TestStaticNestedRecoverVerifiesBeforeStoring(t *testing.T) {
	card := classic1KCard(1)
	store := keys.NewStore()
	good := nfc.Key{0xff, 0xff, 0xff, 0xff, 0xff, 0x01}
	bogus := nfc.Key{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01}
	solver := &fakeSolver{keys: []nfc.Key{bogus, good}}
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(_ context.Context, _ byte, _ nfc.KeyType, key nfc.Key) error {
			if key == good {
				return nil
			}
			return nfc.ErrAuthenticationFailed
		},
	})
	service := workflow.NewStaticNestedService(directExecutor{reader: reader}, store, func(attack.StaticNestedInvocation) attack.AttackEngine {
		return solver
	})
	result, err := service.Recover(context.Background(), workflow.StaticNestedRequest{
		Card:    card,
		Pairs:   []attack.StaticNestedPair{{Nonce: 1, Keystream: 2}, {Nonce: 3, Keystream: 4}},
		Sector:  0,
		KeyType: nfc.KeyTypeA,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if solver.ran != 1 {
		t.Fatalf("solver ran %d times", solver.ran)
	}
	if len(result.Candidates) != 2 {
		t.Fatalf("candidates = %d, want 2", len(result.Candidates))
	}
	if len(result.Verified) != 1 || result.Verified[0] != good {
		t.Fatalf("verified = %X, want the authenticating key", result.Verified)
	}
	if result.Attempted != 2 {
		t.Fatalf("attempted = %d, want 2", result.Attempted)
	}
	if matches := store.Verified(keys.CardID(card)); len(matches) != 1 {
		t.Fatalf("stored matches = %d, want 1", len(matches))
	}
}

func TestStaticNestedRecoverRejectsWrongPairCount(t *testing.T) {
	service := workflow.NewStaticNestedService(nil, keys.NewStore(), nil)
	if _, err := service.Recover(context.Background(), workflow.StaticNestedRequest{}, nil); err == nil {
		t.Fatal("expected a configuration error")
	}
}
