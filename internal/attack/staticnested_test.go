package attack_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
	runtimebundle "github.com/BennyThink/NFCX/internal/runtime"
)

func solverPath(t *testing.T) string {
	t.Helper()
	path, err := attack.StaticNestedPath(runtimebundle.DefaultLocator())
	if err != nil {
		t.Skipf("static-nested solver is not built: %v", err)
	}
	return path
}

func TestStaticNestedSolverRecoversTheDocumentedVector(t *testing.T) {
	path := solverPath(t)
	t.Setenv("NFCX_STATICNESTED_BIN", path)

	card := nfc.CardInfo{UID: []byte{0x46, 0x1d, 0xce, 0x03}, SAK: 0x08}
	engine := attack.NewStaticNestedEngine(runtimebundle.DefaultLocator(), attack.StaticNestedInvocation{
		Card: card,
		Pairs: []attack.StaticNestedPair{
			{Nonce: 0x7eef3586, Keystream: 0xffb02eda},
			{Nonce: 0x322bc14d, Keystream: 0xffc875ca},
		},
	})
	if err := engine.Available(context.Background()); err != nil {
		t.Fatalf("solver not available: %v", err)
	}
	args, err := engine.Arguments()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"461dce03", "7eef3586", "ffb02eda", "322bc14d", "ffc875ca"}
	for index := range want {
		if args[index] != want[index] {
			t.Fatalf("argument %d = %q, want %q", index, args[index], want[index])
		}
	}
	result, err := engine.Run(context.Background(), attack.AttackRequest{}, nil)
	if err != nil {
		t.Fatalf("run: %v (stderr %s)", err, result.Stderr)
	}
	if len(result.Keys) != 1 {
		t.Fatalf("candidates = %d, want 1", len(result.Keys))
	}
	got := result.Keys[0]
	if want := [6]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0x01}; got != want {
		t.Fatalf("recovered key = %X, want %X", got, want)
	}
}

func TestStaticNestedHonoursTheBinaryOverride(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "fake-solver")
	script := "#!/bin/sh\nprintf 'PM3 Static nested --> Found 1 key candidates\\n[ 1 ] abcdef123456\\n'\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NFCX_STATICNESTED_BIN", fake)
	if _, err := attack.StaticNestedPath(nil); err != nil {
		t.Fatalf("override not honoured: %v", err)
	}
}

func TestParseStaticNestedCandidates(t *testing.T) {
	stdout := []byte("MIFARE Classic static nested key recovery\n\nUltra Static nested --> Found 2 key candidates\n[ 1 ] ffffffffff01\n[ 2 ] FFFFFFFFFFFF\n")
	keys, err := attack.ParseStaticNestedCandidates(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("keys = %d, want 2", len(keys))
	}
	if _, err := attack.ParseStaticNestedCandidates([]byte("nothing here")); err == nil {
		t.Fatal("expected an error for output without candidates")
	}
}

func TestParseStaticNestedInput(t *testing.T) {
	card, pairs, err := attack.ParseStaticNestedInput("# captured\n461dce03 7eef3586 ffb02eda 322bc14d ffc875ca\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(card.UID) != 4 || card.UID[0] != 0x46 || card.UID[3] != 0x03 {
		t.Fatalf("uid = %X", card.UID)
	}
	if len(pairs) != 2 || pairs[0].Keystream != 0xffb02eda || pairs[1].Nonce != 0x322bc14d {
		t.Fatalf("pairs = %+v", pairs)
	}
	if _, _, err := attack.ParseStaticNestedInput("461dce03 7eef3586 ffb02eda"); err == nil {
		t.Fatal("one pair must be rejected")
	}
	if _, pairs, err := attack.ParseStaticNestedInput("461dce03 7eef3586 ffb02eda\n461dce03 322bc14d ffc875ca\n"); err != nil || len(pairs) != 2 {
		t.Fatalf("two-line form failed: %v %d", err, len(pairs))
	}
}
