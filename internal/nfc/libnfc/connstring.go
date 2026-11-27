package libnfc

import (
	"os"
	"strings"
)

// supportedUARTBauds are the rates the PN532 UART host interface accepts through
// SetSerialBaudRate. 115200 is the libnfc default and is intentionally absent:
// it needs no command.
var supportedUARTBauds = map[string]struct{}{
	"230400":  {},
	"460800":  {},
	"921600":  {},
	"1152000": {},
}

// RequestedUARTBaud returns the baud rate NFCX should ask for on pn532_uart
// links, taken from NFCX_PN532_BAUD. An empty result keeps libnfc's 115200
// default, so nothing changes unless the user opts in.
func RequestedUARTBaud() string {
	value := strings.TrimSpace(os.Getenv("NFCX_PN532_BAUD"))
	if _, ok := supportedUARTBauds[value]; !ok {
		return ""
	}
	return value
}

// ApplyUARTBaud appends the requested speed to a pn532_uart connstring that does
// not already carry one. Other drivers and explicit speeds are returned
// unchanged, because libnfc's pn532_uart only parses a trailing speed segment.
func ApplyUARTBaud(connString, baud string) string {
	if baud == "" {
		return connString
	}
	if !strings.HasPrefix(strings.ToLower(connString), "pn532_uart:") {
		return connString
	}
	// pn532_uart:<port> has exactly one colon; a speed adds a second one.
	if strings.Count(connString, ":") != 1 {
		return connString
	}
	return connString + ":" + baud
}
