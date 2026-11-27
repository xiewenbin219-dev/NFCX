package attack

import "testing"

func TestDetectStaticNonce(t *testing.T) {
	cases := []struct {
		name   string
		stdout string
		stderr string
		want   bool
	}{
		{"clean run", "Sector: 1, type A, probe 0, distance 162\nFound Key: A [FFFFFFFFFFFF]\n", "", false},
		{"mfoc nested fallthrough stays quiet", "Card is not vulnerable to nested attack\n", "", false},
		{"static encrypted nonce", "Static encrypted nonce detected. Aborted\n", "", true},
		{"static nonce", "tag nonce is static across authentications\n", "", true},
		{"prng not predictable", "", "PRNG is not predictable\n", true},
		{"collection failure", "cannot collect nonces for sector 3\n", "", true},
		{"case insensitive", "STATIC NONCE DETECTED\n", "", true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := detectStaticNonce([]byte(testCase.stdout), []byte(testCase.stderr))
			if testCase.want && got == "" {
				t.Fatal("expected a static-nonce match")
			}
			if !testCase.want && got != "" {
				t.Fatalf("unexpected match %q", got)
			}
		})
	}
}

func TestFirstLineExtractsTheMarkerLine(t *testing.T) {
	stream := []byte("line one\nStatic encrypted nonce detected. Aborted\nline three\n")
	detail := detectStaticNonce(stream)
	if detail != "Static encrypted nonce detected. Aborted" {
		t.Fatalf("detail=%q", detail)
	}
}
