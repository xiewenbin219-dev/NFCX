//go:build libnfc && cgo

// Command targetcapture emulates a MIFARE Classic card on the reader and records
// the authentications a real reader performs against it.
//
//	go run -tags libnfc ./tools/targetcapture -reader pn532_uart:/dev/ttyUSB0:115200 \
//	    -uid 608AC3A1 -wanted 2 -timeout 30s
//
// This is the card-side view: only here does a reader's encrypted nonce become
// observable for a key we do not hold.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/device"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/libnfc"
	runtimebundle "github.com/BennyThink/NFCX/internal/runtime"
	"github.com/BennyThink/NFCX/internal/workflow"
)

func main() {
	readerArg := flag.String("reader", "pn532_uart:/dev/ttyUSB0:115200", "libnfc connection string")
	uidArg := flag.String("uid", "", "card UID to present, 8 hex digits")
	wanted := flag.Int("wanted", 1, "how many authentications to capture")
	timeout := flag.Duration("timeout", 30*time.Second, "overall capture window")
	flag.Parse()

	uid, err := parseUID(*uidArg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "uid: %v\n", err)
		os.Exit(2)
	}

	backend := libnfc.NewBackend()
	manager := device.NewManager(backend, func() nfc.Reader { return backend.NewReader() },
		nil, device.DefaultConfig())
	ctx, cancel := context.WithTimeout(context.Background(), *timeout+time.Minute)
	defer cancel()
	if err := manager.Connect(ctx, *readerArg); err != nil {
		fmt.Fprintf(os.Stderr, "connect: %v\n", err)
		os.Exit(1)
	}
	defer manager.Shutdown()

	service := workflow.NewTargetCaptureService(manager)
	result, err := service.Capture(ctx, workflow.TraceRequest{
		UID: uid, Wanted: *wanted, Timeout: *timeout, PerRead: 5 * time.Second,
	})
	fmt.Println("verdict:", result.Message)
	for index, trace := range result.Traces {
		fmt.Printf("trace %d: block=%02x keyType=%v %s\n", index+1, trace.Block, trace.KeyType, trace.TraceArgument())
	}

	// Each captured trace is enough for mfkey32 to recover the key the reader used.
	locator := runtimebundle.DefaultLocator()
	for index, trace := range result.Traces {
		engine := attack.NewMfkey32Engine(locator, attack.Mfkey32Trace{
			UID: trace.UID, NT0: trace.Nonce, NT1: trace.Nonce,
			NR0: trace.NrEncrypted, AR0: trace.ArEncrypted,
			NR1: trace.NrEncrypted, AR1: trace.ArEncrypted,
		})
		if available := engine.Available(ctx); available != nil {
			fmt.Printf("  mfkey32 unavailable: %v\n", available)
			break
		}
		solved, solveErr := engine.Run(ctx, attack.AttackRequest{}, nil)
		if solveErr != nil {
			fmt.Printf("trace %d: %v\n", index+1, solveErr)
			continue
		}
		for _, key := range solved.Keys {
			fmt.Printf("trace %d -> key %012X\n", index+1, keyBytesToUint64(key))
		}
	}
	if err != nil {
		os.Exit(1)
	}
}

func parseUID(text string) ([]byte, error) {
	cleaned := strings.ToLower(strings.TrimSpace(text))
	if len(cleaned) != 8 {
		return nil, fmt.Errorf("UID must be 8 hex digits, got %q", text)
	}
	uid := make([]byte, 4)
	for index := 0; index < 4; index++ {
		value, err := strconv.ParseUint(cleaned[index*2:index*2+2], 16, 8)
		if err != nil {
			return nil, fmt.Errorf("UID is not hexadecimal: %q", text)
		}
		uid[index] = byte(value)
	}
	return uid, nil
}

func keyBytesToUint64(key nfc.Key) uint64 {
	var value uint64
	for _, b := range key {
		value = value<<8 | uint64(b)
	}
	return value
}
