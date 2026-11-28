//go:build linux

package libnfc

import "testing"

func TestResetUARTStateIgnoresNonUARTConnStrings(t *testing.T) {
	// Must not panic or block on non-UART readers.
	resetUARTState("acr122_usb:003:005")
	resetUARTState("")
	resetUARTState("pn532_uart:")
}

func TestResetUARTStateAcceptsBaudSuffix(t *testing.T) {
	// A missing device makes stty fail, which must stay silent: the reset is
	// best-effort and the real open reports the error.
	resetUARTState("pn532_uart:/dev/does-not-exist:921600")
}
