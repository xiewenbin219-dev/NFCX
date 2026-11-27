package workflow_test

import (
	"context"
	"strings"
	"testing"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/mock"
	"github.com/BennyThink/NFCX/internal/workflow"
)

func mfkey32Trace(t *testing.T) attack.Mfkey32Trace {
	t.Helper()
	if _, err := attack.Mfkey32Path(nil, attack.Mfkey32Classic); err != nil {
		t.Skipf("mfkey32 solver is not built on this platform: %v", err)
	}
	trace, err := attack.ParseMfkey32Input("57DA41DA 01200145 7B70C62C 909121F2 F9206A8B 908B8981")
	if err != nil {
		t.Fatal(err)
	}
	return trace
}

// The recovered key must authenticate against the card before it is stored.
func TestMfkey32RecoverVerifiesAndStores(t *testing.T) {
	card := nfc.CardInfo{UID: []byte{0x57, 0xda, 0x41, 0xda}, ATQA: [2]byte{0, 4}, SAK: 0x08}
	store := keys.NewStore()
	authCalls := 0
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(_ context.Context, block byte, keyType nfc.KeyType, key nfc.Key) error {
			authCalls++
			if block != 0 || keyType != nfc.KeyTypeA {
				return nfc.ErrAuthenticationFailed
			}
			if key == [6]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff} {
				return nil
			}
			return nfc.ErrAuthenticationFailed
		},
	})
	service := workflow.NewMfkey32Service(directExecutor{reader: reader}, store, func(trace attack.Mfkey32Trace) attack.AttackEngine {
		return attack.NewMfkey32Engine(nil, trace)
	})
	result, err := service.Recover(context.Background(), workflow.Mfkey32Request{
		Card: card, Trace: mfkey32Trace(t), Sector: 0, KeyType: nfc.KeyTypeA,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Matched {
		t.Fatalf("key was not verified: %s", result.Detail)
	}
	if result.Key != [6]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff} {
		t.Fatalf("recovered %X", result.Key)
	}
	if authCalls != 1 {
		t.Fatalf("authentication attempts = %d, want 1", authCalls)
	}
	if matches := store.Verified(keys.CardID(card)); len(matches) != 1 {
		t.Fatalf("stored verifications = %d, want 1", len(matches))
	}
}

// A trace captured from a different card must not be written to the store.
func TestMfkey32RecoverRefusesMismatchedCard(t *testing.T) {
	card := nfc.CardInfo{UID: []byte{0x04, 0x02, 0x03, 0x04}, ATQA: [2]byte{0, 4}, SAK: 0x08}
	store := keys.NewStore()
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(context.Context, byte, nfc.KeyType, nfc.Key) error {
			t.Fatal("authentication must not run for a mismatched UID")
			return nil
		},
	})
	service := workflow.NewMfkey32Service(directExecutor{reader: reader}, store, func(trace attack.Mfkey32Trace) attack.AttackEngine {
		return attack.NewMfkey32Engine(nil, trace)
	})
	result, err := service.Recover(context.Background(), workflow.Mfkey32Request{
		Card: card, Trace: mfkey32Trace(t), Sector: 0, KeyType: nfc.KeyTypeA,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Matched {
		t.Fatal("a mismatched trace must not verify")
	}
	if !strings.Contains(result.Detail, "UID") {
		t.Fatalf("detail = %q, want a UID explanation", result.Detail)
	}
	if matches := store.Verified(keys.CardID(card)); len(matches) != 0 {
		t.Fatalf("store was polluted: %d verifications", len(matches))
	}
}
