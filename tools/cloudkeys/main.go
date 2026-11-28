//go:build libnfc && cgo

// Command cloudkeys asks the per-UID key service what it knows about the card on
// the reader, then verifies every returned key against the card and prints the
// ones that actually authenticate.
//
//	go run -tags libnfc ./tools/cloudkeys -reader pn532_uart:/dev/ttyUSB0:115200
//
// Nothing is written to the card and no key is stored: this is a read-only check.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/mifare"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/libnfc"
)

func main() {
	reader := flag.String("reader", "pn532_uart:/dev/ttyUSB0:115200", "libnfc connection string")
	endpoint := flag.String("endpoint", "", "override the key service URL")
	appID := flag.String("appid", "", "override the application id")
	flag.Parse()

	device := libnfc.NewBackend().NewReader()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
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
	fmt.Printf("card: %x  atqa=%x sak=%02x\n", card.UID, card.ATQA, card.SAK)

	client := keys.NewCloudAPI()
	if *endpoint != "" {
		client.Endpoint = *endpoint
	}
	if *appID != "" {
		client.AppID = *appID
	}
	start := time.Now()
	candidates, err := client.LookupKeys(ctx, card.UID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cloud lookup: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("cloud: %d candidates in %.1fs\n", len(candidates), time.Since(start).Seconds())
	if len(candidates) == 0 {
		fmt.Println("cloud: no record for this card")
		return
	}

	layout := mifare.Classic1K
	if card.SAK&0x01 == 0 && len(card.UID) == 4 {
		layout = mifare.Classic1K
	}
	sectors, _ := layout.SectorCount()
	found := 0
	verifyStart := time.Now()
	for _, key := range candidates {
		for sector := 0; sector < sectors; sector++ {
			block, err := layout.TrailerBlock(sector)
			if err != nil {
				continue
			}
			if authErr := device.Authenticate(ctx, byte(block), nfc.KeyTypeA, key); authErr == nil {
				fmt.Printf("  sector %02d Key A = %s\n", sector, keys.Describe(key))
				found++
			}
			if authErr := device.Authenticate(ctx, byte(block), nfc.KeyTypeB, key); authErr == nil {
				fmt.Printf("  sector %02d Key B = %s\n", sector, keys.Describe(key))
				found++
			}
		}
	}
	fmt.Printf("verified %d key/sector pairs in %.1fs (candidates=%d, sectors=%d)\n",
		found, time.Since(verifyStart).Seconds(), len(candidates), sectors)
	if found == 0 {
		fmt.Println("verdict: " + strings.Join([]string{"云端没有这张卡的密钥，需要走字典/攻击流程"}, ""))
	}
}
