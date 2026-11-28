package attack

import "testing"

// The expected values below come from Proxmark3's crapto1 crypto1.c, compiled
// from tools/staticnested/src/crypto1.c with a small harness. Keeping the exact
// numbers here means any drift from the reference implementation fails loudly.
func TestCrypto1MatchesCrapto1Reference(t *testing.T) {
	cases := []struct {
		key      uint64
		initOdd  uint32
		initEven uint32
		bytes    [4]byte
		word     uint32
		endOdd   uint32
		endEven  uint32
	}{
		{
			key:      0xffffffffffff,
			initOdd:  0x00ffffff,
			initEven: 0x00ffffff,
			bytes:    [4]byte{0xff, 0x3f, 0x21, 0x9f},
			word:     0x8e61e36b,
			endOdd:   0x34df5cac,
			endEven:  0x072121cb,
		},
		{
			key:      0xa0a1a2a3a4a5,
			initOdd:  0x0033bb33,
			initEven: 0x0008084c,
			bytes:    [4]byte{0x70, 0xd5, 0xca, 0x79},
			word:     0x481de40e,
			endOdd:   0x9f043910,
			endEven:  0x44837bf1,
		},
		{
			key:      0x000000000001,
			initOdd:  0x00000000,
			initEven: 0x00000008,
			bytes:    [4]byte{0x50, 0x12, 0x96, 0x48},
			word:     0x82b298ed,
			endOdd:   0xb64424c4,
			endEven:  0x11f1ecb1,
		},
	}

	for _, testCase := range cases {
		state := NewCrypto1(testCase.key)
		if state.Odd() != testCase.initOdd || state.Even() != testCase.initEven {
			t.Fatalf("key %012x init = (%08x,%08x); want (%08x,%08x)",
				testCase.key, state.Odd(), state.Even(), testCase.initOdd, testCase.initEven)
		}
		for index := 0; index < 4; index++ {
			got := state.Byte(byte(index*0x11), false)
			if got != testCase.bytes[index] {
				t.Fatalf("key %012x byte %d = %02x; want %02x",
					testCase.key, index, got, testCase.bytes[index])
			}
		}
		if got := state.Word(0x608ac3a1, true); got != testCase.word {
			t.Fatalf("key %012x word = %08x; want %08x", testCase.key, got, testCase.word)
		}
		if state.Odd() != testCase.endOdd || state.Even() != testCase.endEven {
			t.Fatalf("key %012x end = (%08x,%08x); want (%08x,%08x)",
				testCase.key, state.Odd(), state.Even(), testCase.endOdd, testCase.endEven)
		}
	}
}

func TestPRNGSuccessorMatchesReference(t *testing.T) {
	cases := []struct {
		nonce uint32
		steps uint32
		want  uint32
	}{
		{0x12345678, 0, 0x12345678},
		{0x12345678, 1, 0x091a2bbc},
		{0x12345678, 32, 0x8b92ec40},
		{0x608ac3a1, 64, 0xdb983029},
	}
	for _, testCase := range cases {
		if got := PRNGSuccessor(testCase.nonce, testCase.steps); got != testCase.want {
			t.Fatalf("PRNGSuccessor(%08x, %d) = %08x; want %08x",
				testCase.nonce, testCase.steps, got, testCase.want)
		}
	}
}

// A tag nonce that is returned unchanged when advanced is what "static nonce"
// means; the prober relies on this predicate to decide which attack to run.
func TestPRNGSuccessorDetectsStaticNonce(t *testing.T) {
	const staticNonce = uint32(0x608ac3a1)
	if PRNGSuccessor(staticNonce, 1) == staticNonce {
		t.Fatal("a standard nonce must advance; this would make the probe meaningless")
	}
	if got := PRNGSuccessor(staticNonce, 0); got != staticNonce {
		t.Fatalf("zero-step successor changed the nonce: %08x", got)
	}
}

func TestParityHelpers(t *testing.T) {
	if OddParity8(0x00) != 1 || OddParity8(0x01) != 0 || OddParity8(0xff) != 1 {
		t.Fatalf("OddParity8 mismatch: %d %d %d", OddParity8(0), OddParity8(1), OddParity8(0xff))
	}
	// crapto1's evenparity32 is __builtin_parity: 1 when the set-bit count is odd.
	if EvenParity32(0) != 0 || EvenParity32(1) != 1 || EvenParity32(3) != 0 {
		t.Fatalf("EvenParity32 mismatch: %d %d %d", EvenParity32(0), EvenParity32(1), EvenParity32(3))
	}
	// mfoc's oddparity() sets the bit so the byte plus parity has an odd count.
	// Values cross-checked against mfoc's oddparity() (nfc-utils.c): the bit is
	// set so that byte plus parity carries an odd number of ones.
	for value, want := range map[byte]uint8{0x00: 1, 0x01: 0, 0x60: 1, 0xde: 1, 0xff: 1} {
		if got := OddParity8(value); got != want {
			t.Fatalf("OddParity8(%02x) = %d; want %d", value, got, want)
		}
	}
}
