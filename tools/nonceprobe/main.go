//go:build libnfc && cgo

// Command nonceprobe runs the Crypto1 nonce dialogue against a real card and
// reports the PRNG distances, which is what decides whether nested can work.
//
//	go run -tags libnfc ./tools/nonceprobe \
//	    -reader pn532_uart:/dev/ttyUSB0:921600 -samples 10
//
// The key given on the command line must already be a key you hold for that
// sector; the probe only reads nonces, it never writes to the card.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/libnfc"
)

func main() {
	reader := flag.String("reader", "pn532_uart:/dev/ttyUSB0:921600", "libnfc connection string")
	keyText := flag.String("key", "A0A1A2A3A4A5", "known key for the exploit sector, 12 hex digits")
	keyTypeText := flag.String("keytype", "A", "A or B")
	block := flag.Int("block", 4, "any block of the sector whose key is known")
	samples := flag.Int("samples", 10, "how many rounds to collect")
	debug := flag.Bool("debug", false, "print the raw frames of one round")
	flag.Parse()

	key, err := parseKey(*keyText)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nonceprobe: %v\n", err)
		os.Exit(2)
	}
	keyType, err := parseKeyType(*keyTypeText)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nonceprobe: %v\n", err)
		os.Exit(2)
	}

	device := libnfc.NewBackend().NewReader()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := device.Open(ctx, *reader); err != nil {
		fmt.Fprintf(os.Stderr, "open: %v\n", err)
		os.Exit(1)
	}
	defer device.Close()

	card, err := device.CardInfo(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "card info: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("card: %s  atqa=%x sak=%02x\n", formatUID(card.UID), card.ATQA, card.SAK)

	// Pre-flight: an ordinary authentication proves the supplied key really is
	// valid on this card before we spend frames on the Crypto1 dialogue.
	if authErr := device.Authenticate(ctx, byte(*block), keyType, key); authErr != nil {
		fmt.Printf("preflight authenticate: %v\n", authErr)
	} else {
		fmt.Printf("preflight authenticate: ok (sector %d %s)\n", *block/4, *keyTypeText)
	}
	// Re-select: Authenticate leaves the card registered normally.
	if _, err := device.CardInfo(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "reselect: %v\n", err)
		os.Exit(1)
	}

	if *debug {
		frame := attack.BuildAuthFrameForDebug(0x60, byte(*block/4))
		fmt.Printf("debug plain auth frame: %x\n", frame)
		answer, rawErr := device.TransceiveRaw(ctx, frame)
		fmt.Printf("debug raw answer: %x err=%v\n", answer, rawErr)
		if _, reselectErr := device.CardInfo(ctx); reselectErr != nil {
			fmt.Printf("debug reselect: %v\n", reselectErr)
		}
	}

	probe := attack.NewNonceProbe(device, device)
	result, err := probe.Run(ctx, attack.NonceProbeConfig{
		Key:          key,
		KeyType:      keyType,
		ExploitBlock: byte(*block),
		Samples:      *samples,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "probe: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("uid=%08x  samples=%d  median=%d  static=%v\n", result.UID, result.Attempts, result.Median, result.Static)
	for index, sample := range result.Samples {
		fmt.Printf("  [%2d] nt=%08x  suc3=%08x  distance=%d\n", index+1, sample.Nonce, sample.Next, sample.Distance)
	}
	fmt.Printf("verdict: %s\n", result.Verdict)
}

func parseKey(text string) (nfc.Key, error) {
	var key nfc.Key
	cleaned := strings.TrimPrefix(strings.ToLower(strings.ReplaceAll(text, " ", "")), "0x")
	if len(cleaned) != 12 {
		return key, fmt.Errorf("key must be 12 hex digits, got %q", text)
	}
	for index := 0; index < 6; index++ {
		var value byte
		if _, err := fmt.Sscanf(cleaned[index*2:index*2+2], "%02x", &value); err != nil {
			return key, fmt.Errorf("key is not hexadecimal: %q", text)
		}
		key[index] = value
	}
	return key, nil
}

func parseKeyType(text string) (nfc.KeyType, error) {
	switch strings.ToUpper(strings.TrimSpace(text)) {
	case "A":
		return nfc.KeyTypeA, nil
	case "B":
		return nfc.KeyTypeB, nil
	default:
		return 0, fmt.Errorf("key type must be A or B, got %q", text)
	}
}

func formatUID(uid []byte) string {
	parts := make([]string, len(uid))
	for index, value := range uid {
		parts[index] = fmt.Sprintf("%02x", value)
	}
	return strings.Join(parts, " ")
}
