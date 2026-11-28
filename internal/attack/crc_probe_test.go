package attack

import (
	"testing"
)

func TestISO14443ACRCMatchesLibnfcReference(t *testing.T) {
	cases := []struct {
		frame []byte
		want  uint16
	}{
		{[]byte{0x60, 0x00}, 0x7bf5},
		{[]byte{0x60, 0x01}, 0x6a7c},
		{[]byte{0x61, 0x0f}, 0x9ada},
	}
	for _, testCase := range cases {
		if got := ISO14443ACRC(testCase.frame); got != testCase.want {
			t.Fatalf("ISO14443ACRC(%x) = %04x; want %04x", testCase.frame, got, testCase.want)
		}
	}
}
