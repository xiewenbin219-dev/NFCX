package workflow_test

import (
	"context"
	"testing"

	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/mock"
	"github.com/BennyThink/NFCX/internal/workflow"
)

// A card that rejects the whole core dictionary is not a dictionary target: the
// scan must stop instead of grinding the extended list, and must say so.
func TestKeyScanStopsAfterCoreMissAndSignalsAttack(t *testing.T) {
	card := classic1KCard(1)
	store := keys.NewStore() // 703 built-in keys, 57 of them core
	attempted := 0
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(context.Context, byte, nfc.KeyType, nfc.Key) error {
			attempted++
			return nfc.ErrAuthenticationFailed
		},
	})
	result, err := workflow.NewKeyScanService(directExecutor{reader: reader}, store).
		Scan(context.Background(), workflow.KeyScanRequest{Card: card}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !result.NeedsAttack {
		t.Fatal("a full core-tier miss must set NeedsAttack")
	}
	// 16 sectors x 2 slots x 57 core keys = 1824 upper bound; the extended
	// dictionary (646 more) must never be touched.
	if limit := 16 * 2 * 60; attempted > limit {
		t.Fatalf("scan attempted %d keys, expected at most %d (extended tier must be skipped)", attempted, limit)
	}
}

// Card selection is an anticollision round trip; it must happen once per sector
// per pass, not once per candidate key.
func TestKeyScanSelectsCardOncePerSector(t *testing.T) {
	card := classic1KCard(1)
	store := keys.NewStore()
	winner, err := keys.ParseKey("FFFFFFFFFFFF")
	if err != nil {
		t.Fatal(err)
	}
	selects := 0
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) {
			selects++
			return card, nil
		},
		Authenticate: func(_ context.Context, _ byte, _ nfc.KeyType, key nfc.Key) error {
			if key == winner {
				return nil
			}
			return nfc.ErrAuthenticationFailed
		},
	})
	result, err := workflow.NewKeyScanService(directExecutor{reader: reader}, store).
		Scan(context.Background(), workflow.KeyScanRequest{Card: card}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) != 32 {
		t.Fatalf("matches = %d, want 32", len(result.Matches))
	}
	// 16 sectors x 2 passes is the ceiling; the old per-candidate selection did
	// thousands.
	if selects > 40 {
		t.Fatalf("card selected %d times, expected at most 40 (one per sector per pass)", selects)
	}
}

// The extended tier is still attempted when the core tier partially works,
// because partial coverage is what unlocks the nested attack.
func TestKeyScanFallsBackToExtendedTierAfterPartialCoreHit(t *testing.T) {
	card := classic1KCard(1)
	store := keys.NewStore()
	coreKey, err := keys.ParseKey("FFFFFFFFFFFF")
	if err != nil {
		t.Fatal(err)
	}
	// A key that only lives in the extended dictionary.
	extendedKey, err := keys.ParseKey("5EC39B022F2B")
	if err != nil {
		t.Fatal(err)
	}
	if tier := store.Tier(keyIDFor(t, store, extendedKey)); tier != keys.TierExtended {
		t.Fatalf("expected extended tier, got %d", tier)
	}
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(_ context.Context, _ byte, keyType nfc.KeyType, key nfc.Key) error {
			if keyType == nfc.KeyTypeA && key == coreKey {
				return nil
			}
			if keyType == nfc.KeyTypeB && key == extendedKey {
				return nil
			}
			return nfc.ErrAuthenticationFailed
		},
	})
	result, err := workflow.NewKeyScanService(directExecutor{reader: reader}, store).
		Scan(context.Background(), workflow.KeyScanRequest{Card: card}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) != 32 {
		t.Fatalf("matches = %d, want 32 (key A from core, key B from extended)", len(result.Matches))
	}
	if result.NeedsAttack {
		t.Fatal("partial core coverage must keep the extended pass and clear NeedsAttack")
	}
}

func keyIDFor(t *testing.T, store *keys.Store, key nfc.Key) string {
	t.Helper()
	for _, record := range store.Candidates("", 0, nfc.KeyTypeA) {
		if record.Value == key {
			return record.ID
		}
	}
	t.Fatalf("key %X is not in the store", key)
	return ""
}
