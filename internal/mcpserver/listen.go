package mcpserver

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/BennyThink/NFCX/app"
)

// DefaultListenAddr is where the GUI exposes MCP. Loopback only: the control
// surface can drive a reader and write cards, so it must never leave the host.
const DefaultListenAddr = "127.0.0.1:7832"

// ListenAddrFromEnv returns the configured address, or "" when the built-in
// server is disabled (NFCX_MCP_LISTEN=off).
func ListenAddrFromEnv() string {
	value, configured := os.LookupEnv("NFCX_MCP_LISTEN")
	if !configured {
		return DefaultListenAddr
	}
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "off", "0", "false", "no":
		return ""
	case "":
		return DefaultListenAddr
	}
	return value
}

// Listen serves MCP over TCP for every accepted connection, all sharing one
// app.Service and one event collector. It returns once the listener is closed.
func Listen(addr string, service *app.Service, collector *Collector) (net.Listener, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("mcpserver: listen %s: %w", addr, err)
	}
	go func() {
		var mu sync.Mutex
		for {
			connection, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				mu.Lock() // one client at a time: shared service, shared reader
				defer mu.Unlock()
				_ = Serve(service, collector, conn, conn)
			}(connection)
		}
	}()
	return listener, nil
}
