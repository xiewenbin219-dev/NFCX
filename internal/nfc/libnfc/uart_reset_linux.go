//go:build linux

package libnfc

import (
	"os/exec"
	"strings"
)

// resetUARTState clears whatever a previous libnfc process left on the UART.
//
// Symptom without it: the next open fails and the driver reports
// "Serial port already claimed: /dev/ttyUSB0" even though nothing holds the
// port (flock and TIOCEXCL both succeed right after). Reproduced 3/3 on a CH340
// PN532; `stty -F <port> 115200 raw -echo` clears it every time, while a
// cfmakeraw/tcsetattr reset from C does not, so the proven sequence is used.
func resetUARTState(connString string) {
	const prefix = "pn532_uart:"
	if !strings.HasPrefix(connString, prefix) {
		return
	}
	path := strings.TrimPrefix(connString, prefix)
	if index := strings.LastIndexByte(path, ':'); index > 0 {
		path = path[:index]
	}
	if path == "" {
		return
	}
	_ = exec.Command("stty", "-F", path, "115200", "raw", "-echo").Run()
}
