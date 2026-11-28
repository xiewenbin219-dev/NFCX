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
// links.
//
// 921600 is the default because it measured 18.3 authentications/second versus
// 11.5 at 115200 on a CH340 PN532; libnfc now probes the fast link first and
// rolls the chip back when it does not answer, so a reader that cannot do it
// still opens (one extra ~20 ms probe). NFCX_PN532_BAUD overrides the choice and
// an empty string forces libnfc's 115200 default.
func RequestedUARTBaud() string {
	value, configured := os.LookupEnv("NFCX_PN532_BAUD")
	if configured {
		value = strings.TrimSpace(value)
		if _, ok := supportedUARTBauds[value]; !ok {
			return ""
		}
		return value
	}
	return "921600"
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
