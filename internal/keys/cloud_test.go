package keys_test

import (
	"encoding/hex"
	"os"
	"testing"

	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
)

func writeBlob(t *testing.T, raw []byte) string {
	t.Helper()
	path := t.TempDir() + "/key.bin"
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadCloudDictionaryReadsBinaryRecordsInOrder(t *testing.T) {
	first, _ := hex.DecodeString("FFFFFFFFFFFF")
	second, _ := hex.DecodeString("A0A1A2A3A4A5")
	duplicate, _ := hex.DecodeString("FFFFFFFFFFFF")
	raw := append([]byte{}, first...)
	raw = append(raw, second...)
	raw = append(raw, duplicate...)
	cloud, err := keys.LoadCloudDictionary(writeBlob(t, raw))
	if err != nil {
		t.Fatal(err)
	}
	if cloud.Len() != 2 {
		t.Fatalf("unique keys = %d, want 2 (duplicates dropped)", cloud.Len())
	}
	top := cloud.Top(2)
	if len(top) != 2 || top[0] != [6]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff} ||
		top[1] != [6]byte{0xa0, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5} {
		t.Fatalf("order not preserved: %X", top)
	}
	if !cloud.Contains(nfc.Key{0xa0, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5}) {
		t.Fatal("Contains() missed a loaded key")
	}
	if got := cloud.Top(10); len(got) != 2 {
		t.Fatalf("Top(10) returned %d keys, want 2", len(got))
	}
}

func TestLoadCloudDictionaryReadsTextDictionaries(t *testing.T) {
	path := t.TempDir() + "/keys.txt"
	body := "# comment\nFFFFFFFFFFFF\n# mid comment\na0a1a2a3a4a5\nbad-line\n\nFFFFFFFFFFFF\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cloud, err := keys.LoadCloudDictionary(path)
	if err != nil {
		t.Fatal(err)
	}
	if cloud.Len() != 2 {
		t.Fatalf("unique keys = %d, want 2", cloud.Len())
	}
}

func TestLoadCloudDictionaryRejectsEmptyFiles(t *testing.T) {
	if _, err := keys.LoadCloudDictionary(writeBlob(t, nil)); err == nil {
		t.Fatal("expected an error for an empty dictionary")
	}
	if _, err := keys.LoadCloudDictionary(""); err == nil {
		t.Fatal("expected an error for an empty path")
	}
}

// The real PCR532 cloud dictionary is 1.9M records; this test only runs when it
// has been downloaded, so CI stays hermetic.
func TestLoadRealCloudDictionary(t *testing.T) {
	path := os.Getenv("NFCX_CLOUD_KEYS")
	if path == "" {
		t.Skip("NFCX_CLOUD_KEYS is not set")
	}
	cloud, err := keys.LoadCloudDictionary(path)
	if err != nil {
		t.Fatal(err)
	}
	if cloud.Len() < 1_000_000 {
		t.Fatalf("loaded only %d keys, expected the full cloud list", cloud.Len())
	}
	t.Logf("%s", cloud.Summary())
}
