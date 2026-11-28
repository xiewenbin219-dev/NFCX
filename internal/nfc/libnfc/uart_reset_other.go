//go:build !linux

package libnfc

// resetUARTState is a no-op outside Linux: the stale-termios problem is a
// Linux tty behaviour seen with CH340 adapters.
func resetUARTState(string) {}
