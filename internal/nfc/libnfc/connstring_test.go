package libnfc

import (
	"os"
	"testing"
)

func TestRequestedUARTBaudOnlyAcceptsSupportedRates(t *testing.T) {
	for _, value := range []string{"230400", "460800", "921600", "1152000"} {
		t.Setenv("NFCX_PN532_BAUD", value)
		if got := RequestedUARTBaud(); got != value {
			t.Fatalf("RequestedUARTBaud() = %q, want %q", got, value)
		}
	}
	for _, value := range []string{"", "115200", "9600", "fast", "921600x"} {
		t.Setenv("NFCX_PN532_BAUD", value)
		if got := RequestedUARTBaud(); got != "" {
			t.Fatalf("RequestedUARTBaud() with %q = %q, want empty", value, got)
		}
	}
}

func TestApplyUARTBaud(t *testing.T) {
	cases := []struct{ conn, baud, want string }{
		{"pn532_uart:/dev/ttyUSB0", "921600", "pn532_uart:/dev/ttyUSB0:921600"},
		{"pn532_uart:/dev/ttyUSB0", "", "pn532_uart:/dev/ttyUSB0"},
		// An explicit speed always wins.
		{"pn532_uart:/dev/ttyUSB0:460800", "921600", "pn532_uart:/dev/ttyUSB0:460800"},
		// Other drivers are never rewritten.
		{"acr122_usb:001:002", "921600", "acr122_usb:001:002"},
		{"pn532_i2c:/dev/i2c-1", "921600", "pn532_i2c:/dev/i2c-1"},
	}
	for _, testCase := range cases {
		if got := ApplyUARTBaud(testCase.conn, testCase.baud); got != testCase.want {
			t.Fatalf("ApplyUARTBaud(%q,%q) = %q, want %q", testCase.conn, testCase.baud, got, testCase.want)
		}
	}
}

// 921600 is the default now: it measured 1.6x faster than 115200 on a CH340
// PN532, and libnfc rolls back when a reader cannot do it.
func TestRequestedUARTBaudDefaultsToFastLink(t *testing.T) {
	t.Setenv("NFCX_PN532_BAUD", "")
	os.Unsetenv("NFCX_PN532_BAUD")
	if got := RequestedUARTBaud(); got != "921600" {
		t.Fatalf("RequestedUARTBaud() = %q, want 921600", got)
	}
}
