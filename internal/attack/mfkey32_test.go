package attack_test

import (
	"context"
	"testing"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
)

func TestParseMfkey32InputClassicAndMoebius(t *testing.T) {
	classic, err := attack.ParseMfkey32Input("57DA41DA 01200145 7B70C62C 909121F2 F9206A8B 908B8981")
	if err != nil {
		t.Fatal(err)
	}
	if classic.Variant != attack.Mfkey32Classic {
		t.Fatalf("variant = %s, want mfkey32", classic.Variant)
	}
	if classic.UID != 0x57DA41DA || classic.NT0 != 0x01200145 || classic.NT1 != classic.NT0 {
		t.Fatalf("classic trace parsed wrong: %+v", classic)
	}

	moebius, err := attack.ParseMfkey32Input("uid=12345678 nt0=1AD8DF2B nr0=1D316024 ar0=620EF048 nt1=30D6CB07 nr1=C52077E2 ar1=837AC61A")
	if err != nil {
		t.Fatal(err)
	}
	if moebius.Variant != attack.Mfkey32Moebius || moebius.NT1 != 0x30D6CB07 {
		t.Fatalf("moebius trace parsed wrong: %+v", moebius)
	}

	if _, err := attack.ParseMfkey32Input("1234 5678"); err == nil {
		t.Fatal("expected an error for a two-word trace")
	}
	if _, err := attack.ParseMfkey32Input("zzzz 01200145 7B70C62C 909121F2 F9206A8B 908B8981"); err == nil {
		t.Fatal("expected an error for a non-hex word")
	}
}

// Runs the vendored solver against upstream's published vectors.
func TestMfkey32RecoversUpstreamVectors(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		variant attack.Mfkey32Variant
		want    nfc.Key
	}{
		{
			name:    "classic",
			input:   "57DA41DA 01200145 7B70C62C 909121F2 F9206A8B 908B8981",
			variant: attack.Mfkey32Classic,
			want:    nfc.Key{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		},
		{
			name:    "moebius-1",
			input:   "12345678 1AD8DF2B 1D316024 620EF048 30D6CB07 C52077E2 837AC61A",
			variant: attack.Mfkey32Moebius,
			want:    nfc.Key{0xa0, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5},
		},
		{
			name:    "moebius-2",
			input:   "52B0F519 5417D1F8 4D545EA7 E15AC8C2 A1BA88C6 DAC1A7F4 5AE5C37F",
			variant: attack.Mfkey32Moebius,
			want:    nfc.Key{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			trace, err := attack.ParseMfkey32Input(testCase.input)
			if err != nil {
				t.Fatal(err)
			}
			if trace.Variant != testCase.variant {
				t.Fatalf("variant = %s, want %s", trace.Variant, testCase.variant)
			}
			if _, pathErr := attack.Mfkey32Path(nil, testCase.variant); pathErr != nil {
				t.Skipf("solver is not built on this platform: %v", pathErr)
			}
			engine := attack.NewMfkey32Engine(nil, trace)
			result, err := engine.Run(context.Background(), attack.AttackRequest{Timeout: 60e9}, nil)
			if err != nil {
				t.Fatalf("solver failed: %v (stdout=%s stderr=%s)", err, result.Stdout, result.Stderr)
			}
			if len(result.Keys) != 1 || result.Keys[0] != testCase.want {
				t.Fatalf("recovered %X, want %X", result.Keys, testCase.want)
			}
			t.Logf("%s recovered %X in %v", engine.Name(), result.Keys[0], result.FinishedAt.Sub(result.StartedAt))
		})
	}
}

// mfkey64 recovers the key from a single complete authentication exchange,
// which is exactly what card emulation captures from a real reader.
func TestMfkey64RecoversUpstreamVector(t *testing.T) {
	trace, err := attack.ParseMfkey32Input("9C599B32 82A4166C A1E458CE 6EEA41E0 5CADF439")
	if err != nil {
		t.Fatal(err)
	}
	if trace.Variant != attack.Mfkey64 || trace.AT != 0x5CADF439 {
		t.Fatalf("parsed trace = %+v", trace)
	}
	if _, pathErr := attack.Mfkey32Path(nil, attack.Mfkey64); pathErr != nil {
		t.Skipf("mfkey64 is not built on this platform: %v", pathErr)
	}
	engine := attack.NewMfkey32Engine(nil, trace)
	result, err := engine.Run(context.Background(), attack.AttackRequest{Timeout: 60e9}, nil)
	if err != nil {
		t.Fatalf("solver failed: %v (stderr=%s)", err, result.Stderr)
	}
	want := nfc.Key{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	if len(result.Keys) != 1 || result.Keys[0] != want {
		t.Fatalf("recovered %X, want %X", result.Keys, want)
	}
}
