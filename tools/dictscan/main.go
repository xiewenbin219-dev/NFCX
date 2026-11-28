//go:build libnfc && cgo

// Command dictscan walks a key dictionary against the card's unresolved slots.
//
// This is what PCR532 actually does: no probing, no attack selection — it simply
// authenticates every key from key.bin until the sector opens. It is slow by
// nature (tens of milliseconds per key) but it is the one path that works on
// cards immune to nested and static-nested attacks.
//
//	go run -tags libnfc ./tools/dictscan \
//	    -dict ~/.config/nfcx/key.bin -sectors 0,4,5,6,7,8,9 -limit 200000
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/mifare"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/libnfc"
)

func main() {
	readerArg := flag.String("reader", "pn532_uart:/dev/ttyUSB0:115200", "libnfc connection string")
	dictPath := flag.String("dict", "", "key dictionary (key.bin or a text list)")
	sectorsArg := flag.String("sectors", "", "comma separated sectors to open, e.g. 0,4,5")
	limit := flag.Int("limit", 200000, "how many keys to try")
	keyTypes := flag.String("keytypes", "AB", "which keys to try per sector: A, B or AB")
	flag.Parse()

	if *dictPath == "" {
		fmt.Fprintln(os.Stderr, "dictscan: -dict is required")
		os.Exit(2)
	}
	targets, err := parseSectors(*sectorsArg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dictscan: %v\n", err)
		os.Exit(2)
	}

	fmt.Printf("loading %s\n", *dictPath)
	loadStart := time.Now()
	dictionary, err := keys.LoadCloudDictionary(*dictPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dictscan: %v\n", err)
		os.Exit(1)
	}
	list := dictionary.Top(dictionary.Len())
	fmt.Printf("dictionary: %d unique keys in %.1fs\n", len(list), time.Since(loadStart).Seconds())
	if *limit > 0 && len(list) > *limit {
		list = list[:*limit]
	}

	device := libnfc.NewBackend().NewReader()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := device.Open(ctx, *readerArg); err != nil {
		fmt.Fprintf(os.Stderr, "dictscan: open: %v\n", err)
		os.Exit(1)
	}
	defer device.Close()

	card, err := device.CardInfo(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dictscan: card info: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("card: %x  atqa=%x sak=%02x\n", card.UID, card.ATQA, card.SAK)

	layout := mifare.Classic1K
	pending := make([]int, len(targets))
	copy(pending, targets)
	found := map[int]map[nfc.KeyType]nfc.Key{}

	start := time.Now()
	attempts := 0
	lastReport := start
	for _, key := range list {
		if len(pending) == 0 {
			break
		}
		for index := 0; index < len(pending); index++ {
			sector := pending[index]
			trailer, blockErr := layout.TrailerBlock(sector)
			if blockErr != nil {
				continue
			}
			opened := false
			for _, keyType := range keyTypeList(*keyTypes) {
				attempts++
				if authErr := device.Authenticate(ctx, byte(trailer), keyType, key); authErr != nil {
					continue
				}
				if found[sector] == nil {
					found[sector] = map[nfc.KeyType]nfc.Key{}
				}
				found[sector][keyType] = key
				fmt.Printf("HIT sector %02d Key %s = %012X  (key #%d, %.1fs)\n",
					sector, keyTypeName(keyType), keyToUint64(key), attempts, time.Since(start).Seconds())
				opened = true
			}
			if opened && len(found[sector]) >= len(keyTypeList(*keyTypes)) {
				pending = append(pending[:index], pending[index+1:]...)
				index--
			}
		}
		if time.Since(lastReport) > 15*time.Second {
			lastReport = time.Now()
			elapsed := time.Since(start).Seconds()
			rate := float64(attempts) / elapsed
			remaining := len(list) * len(keyTypeList(*keyTypes)) * len(pending)
			fmt.Printf("  ... %d attempts, %.1f/s, %d sectors left, ETA %.0f min (tried key %s)\n",
				attempts, rate, len(pending), float64(remaining)/rate/60, keys.Describe(key))
		}
	}

	elapsed := time.Since(start)
	fmt.Printf("\ndone: %d attempts in %.0fs (%.1f/s)\n", attempts, elapsed.Seconds(), float64(attempts)/elapsed.Seconds())
	for sector, byType := range found {
		for keyType, key := range byType {
			fmt.Printf("  sector %02d Key %s = %012X\n", sector, keyTypeName(keyType), keyToUint64(key))
		}
	}
	if len(pending) > 0 {
		fmt.Printf("unresolved sectors: %v\n", pending)
	}
}

func parseSectors(text string) ([]int, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("-sectors is required")
	}
	var sectors []int
	for _, part := range strings.Split(text, ",") {
		value, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || value < 0 || value > 39 {
			return nil, fmt.Errorf("invalid sector %q", part)
		}
		sectors = append(sectors, value)
	}
	return sectors, nil
}

func keyTypeList(text string) []nfc.KeyType {
	switch strings.ToUpper(strings.TrimSpace(text)) {
	case "A":
		return []nfc.KeyType{nfc.KeyTypeA}
	case "B":
		return []nfc.KeyType{nfc.KeyTypeB}
	default:
		return []nfc.KeyType{nfc.KeyTypeA, nfc.KeyTypeB}
	}
}

func keyTypeName(keyType nfc.KeyType) string {
	if keyType == nfc.KeyTypeB {
		return "B"
	}
	return "A"
}

func keyToUint64(key nfc.Key) uint64 {
	var value uint64
	for _, b := range key {
		value = value<<8 | uint64(b)
	}
	return value
}
