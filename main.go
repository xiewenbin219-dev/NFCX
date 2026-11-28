package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/BennyThink/NFCX/internal/desktop"
	"github.com/BennyThink/NFCX/internal/mcpserver"
)

// Wails v2 runs build analysis from the repository root.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// --mcp runs the headless MCP server on stdio instead of the GUI, so an AI
	// client can drive the same operations and read every event back.
	for _, arg := range os.Args[1:] {
		if arg == "--mcp" {
			if err := mcpserver.Run(os.Stdin, os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, "nfcx mcp:", err)
				os.Exit(1)
			}
			return
		}
	}
	if err := desktop.Execute(assets, os.Args, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
