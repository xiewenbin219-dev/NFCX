// Package desktop wires the application service to the Wails desktop shell.
package desktop

import (
	"context"
	"fmt"
	"io/fs"
	"os"

	nfcxapp "github.com/BennyThink/NFCX/app"
	"github.com/BennyThink/NFCX/internal/mcpserver"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

// Run starts the NFCX desktop window using the supplied embedded frontend.
func Run(assets fs.FS) error {
	application := nfcxapp.NewApplication()
	return wails.Run(&options.App{
		Title:         "NFCX",
		Width:         1280,
		Height:        820,
		DisableResize: false,
		MinWidth:      1040,
		MinHeight:     680,
		Mac: &mac.Options{
			DisableZoom: false,
		},
		BackgroundColour: &options.RGBA{R: 12, G: 18, B: 27, A: 1},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  startup(application),
		OnShutdown: application.Shutdown,
		Bind: []interface{}{
			application.Bindings(),
		},
	})
}

// startup runs the normal application startup and then, unless disabled, exposes
// the running instance over MCP on loopback. The window keeps the reader; an
// agent driving the socket shares this very service instance, so both see the
// same device, the same keys and the same event stream.
func startup(application *nfcxapp.Application) func(context.Context) {
	return func(ctx context.Context) {
		application.Startup(ctx)
		addr := mcpserver.ListenAddrFromEnv()
		if addr == "" {
			return
		}
		collector := mcpserver.NewCollector(0)
		application.AddEventSink(collector)
		listener, err := mcpserver.Listen(addr, application.Service(), collector)
		if err != nil {
			fmt.Fprintf(os.Stderr, "nfcx mcp: %v\n", err)
			return
		}
		fmt.Fprintf(os.Stderr, "nfcx mcp: listening on %s (json-rpc over tcp)\n", listener.Addr())
	}
}
