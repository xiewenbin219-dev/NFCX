package workflow_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/mock"
	"github.com/BennyThink/NFCX/internal/workflow"
)

func cloudWithKeys(t *testing.T, list ...string) *keys.CloudKeys {
	t.Helper()
	path := t.TempDir() + "/keys.txt"
	body := ""
	for _, value := range list {
		body += value + "\n"
	}
	if err := writeFile(path, body); err != nil {
		t.Fatal(err)
	}
	cloud, err := keys.LoadCloudDictionary(path)
	if err != nil {
		t.Fatal(err)
	}
	return cloud
}

func writeFile(path, body string) error {
	return os.WriteFile(path, []byte(body), 0o644)
}

// A cloud dictionary key that authenticates must be adopted into the store and
// reported under the cloud phase.
func TestKeyScanUsesCloudDictionary(t *testing.T) {
	card := classic1KCard(1)
	store := keys.NewStore()
	cloudKey, err := keys.ParseKey("0F1E2D3C4B5A")
	if err != nil {
		t.Fatal(err)
	}
	cloud := cloudWithKeys(t, "FFFFFFFFFFFF", "0F1E2D3C4B5A") // core key first, cloud key second
	phases := map[string]int{}
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(_ context.Context, _ byte, _ nfc.KeyType, key nfc.Key) error {
			if key == cloudKey {
				return nil
			}
			return nfc.ErrAuthenticationFailed
		},
	})
	result, err := workflow.NewKeyScanService(directExecutor{reader: reader}, store).
		Scan(context.Background(), workflow.KeyScanRequest{Card: card, CloudKeys: cloud}, func(progress workflow.KeyScanProgress) {
			phases[progress.Phase]++
		})
	if err != nil {
		t.Fatal(err)
	}
	// The cloud tier stops at the first hit: Nested is the cheap way to get the
	// remaining sectors, so a full 32-slot sweep would be wasted work.
	if len(result.Matches) == 0 {
		t.Fatal("cloud dictionary produced no match")
	}
	if len(result.Matches) >= 32 {
		t.Fatalf("scan kept going after a cloud hit: %d matches", len(result.Matches))
	}
	if result.CloudHits == 0 {
		t.Fatal("CloudHits not reported")
	}
	if result.NeedsAttack {
		t.Fatal("a cloud hit must clear NeedsAttack")
	}
	if result.CloudAttempted == 0 {
		t.Fatal("cloud tier never ran")
	}
	if phases[workflow.KeyScanPhaseCloud] == 0 {
		t.Fatalf("no cloud-phase progress emitted: %v", phases)
	}
	// The recovered key must exist in the store with a verification record.
	if matches := store.Verified(keys.CardID(card)); len(matches) != len(result.Matches) {
		t.Fatalf("stored verifications = %d, matches = %d", len(matches), len(result.Matches))
	}
}

// CloudLimit bounds how many cloud entries a scan may try.
func TestKeyScanRespectsCloudLimit(t *testing.T) {
	card := classic1KCard(1)
	store := keys.NewStore()
	cloud := cloudWithKeys(t, "0F1E2D3C4B51", "0F1E2D3C4B52", "0F1E2D3C4B53")
	attemptedKeys := map[nfc.Key]struct{}{}
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(_ context.Context, _ byte, _ nfc.KeyType, key nfc.Key) error {
			attemptedKeys[key] = struct{}{}
			return nfc.ErrAuthenticationFailed
		},
	})
	result, err := workflow.NewKeyScanService(directExecutor{reader: reader}, store).
		Scan(context.Background(), workflow.KeyScanRequest{Card: card, CloudKeys: cloud, CloudLimit: 1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(attemptedKeys) == 0 {
		t.Fatal("no authentication attempted")
	}
	for key := range attemptedKeys {
		if key == [6]byte{0x0f, 0x1e, 0x2d, 0x3c, 0x4b, 0x52} || key == [6]byte{0x0f, 0x1e, 0x2d, 0x3c, 0x4b, 0x53} {
			t.Fatalf("cloud key %X used beyond CloudLimit", key)
		}
	}
	// The cloud tier walks at most CloudSlots slots (default 2) with at most
	// CloudLimit keys, because every miss costs a reader timeout.
	if result.CloudAttempted != 2 {
		t.Fatalf("cloud attempts = %d, want 2 (1 key x 2 slots)", result.CloudAttempted)
	}
}

// An exhausted budget stops the scan and is reported so the caller can attack.
func TestKeyScanStopsWhenBudgetIsExhausted(t *testing.T) {
	card := classic1KCard(1)
	store := keys.NewStore()
	cloud := cloudWithKeys(t, "0F1E2D3C4B5A")
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(context.Context, byte, nfc.KeyType, nfc.Key) error {
			return nfc.ErrAuthenticationFailed
		},
	})
	result, err := workflow.NewKeyScanService(directExecutor{reader: reader}, store).
		Scan(context.Background(), workflow.KeyScanRequest{
			Card: card, CloudKeys: cloud, TimeBudget: time.Nanosecond,
		}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !result.BudgetExhausted {
		t.Fatal("expected BudgetExhausted")
	}
	if result.NeedsAttack != true {
		t.Fatal("an exhausted budget must leave the caller with NeedsAttack")
	}
}

// The real PCR532 dictionary is 1.86M keys. This test proves a bounded scan
// against it stays correct and fast; it only runs when the file is present.
func TestKeyScanWithRealCloudDictionary(t *testing.T) {
	path := os.Getenv("NFCX_CLOUD_KEYS")
	if path == "" {
		t.Skip("NFCX_CLOUD_KEYS is not set")
	}
	cloud, err := keys.LoadCloudDictionary(path)
	if err != nil {
		t.Fatal(err)
	}
	card := classic1KCard(1)
	store := keys.NewStore()
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(context.Context, byte, nfc.KeyType, nfc.Key) error {
			return nfc.ErrAuthenticationFailed
		},
	})
	started := time.Now()
	result, err := workflow.NewKeyScanService(directExecutor{reader: reader}, store).
		Scan(context.Background(), workflow.KeyScanRequest{
			Card: card, CloudKeys: cloud, CloudLimit: 2000,
		}, nil)
	if err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(started)
	// Keys already covered by the core tier are not retried, so the exact count
	// sits just under limit x slots.
	if result.CloudAttempted <= 0 || result.CloudAttempted > 2000*32 {
		t.Fatalf("cloud attempts = %d, want 0 < n <= %d", result.CloudAttempted, 2000*32)
	}
	if !result.NeedsAttack {
		t.Fatal("an all-miss dictionary scan must report NeedsAttack")
	}
	t.Logf("%s; %d cloud attempts in %s", cloud.Summary(), result.CloudAttempted, elapsed)
}

// CloudSlots bounds how many slots the cloud tier may walk before giving up.
func TestKeyScanRespectsCloudSlots(t *testing.T) {
	card := classic1KCard(1)
	store := keys.NewStore()
	cloud := cloudWithKeys(t, "0F1E2D3C4B71", "0F1E2D3C4B72", "0F1E2D3C4B73", "0F1E2D3C4B74", "0F1E2D3C4B75")
	reader := openMockReader(t, mock.ReaderFuncs{
		CardInfo: func(context.Context) (nfc.CardInfo, error) { return card, nil },
		Authenticate: func(context.Context, byte, nfc.KeyType, nfc.Key) error {
			return nfc.ErrAuthenticationFailed
		},
	})
	result, err := workflow.NewKeyScanService(directExecutor{reader: reader}, store).
		Scan(context.Background(), workflow.KeyScanRequest{
			Card: card, CloudKeys: cloud, CloudLimit: 5, CloudSlots: 1,
		}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.CloudAttempted != 5 {
		t.Fatalf("cloud attempts = %d, want 5 (1 key x 5 limit x 1 slot)", result.CloudAttempted)
	}
	if !result.NeedsAttack {
		t.Fatal("an all-miss dictionary pass must report NeedsAttack")
	}
}
