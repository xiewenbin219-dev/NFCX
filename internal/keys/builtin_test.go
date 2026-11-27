package keys_test

import (
	"testing"

	"github.com/BennyThink/NFCX/internal/keys"
)

// The built-in dictionary must stay large enough to cover the public vendor and
// community defaults; the extended list is what makes a dictionary-only read
// succeed on cards whose keys are not in a conservative transport list.
func TestBuiltinDictionaryCoversExtendedLists(t *testing.T) {
	builtin := keys.Builtin()
	if len(builtin) < 600 {
		t.Fatalf("builtin dictionary has %d keys, expected at least 600", len(builtin))
	}
	seen := make(map[[6]byte]struct{}, len(builtin))
	for _, key := range builtin {
		if _, duplicate := seen[key]; duplicate {
			t.Fatalf("duplicate builtin key %X", key)
		}
		seen[key] = struct{}{}
	}
}
