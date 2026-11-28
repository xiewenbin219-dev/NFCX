//go:build libnfc && cgo

// Command staticnestedrun collects the two (nonce, keystream) pairs a static-nonce
// card needs and feeds them to the offline solver, then proves every candidate
// against the card.
//
//	go run -tags libnfc ./tools/staticnestedrun \
//	    -reader pn532_uart:/dev/ttyUSB0:115200 \
//	    -seeds A0A1A2A3A4A5@7,FFFFFFFFFFFF@10 -sector 0 -keytype A
//
// Nothing is written to the card: collection only reads nonces and verification
// only authenticates.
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
	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/nfc/libnfc"
	runtimebundle "github.com/BennyThink/NFCX/internal/runtime"
	"github.com/BennyThink/NFCX/internal/workflow"
)

func main() {
	readerArg := flag.String("reader", "pn532_uart:/dev/ttyUSB0:115200", "libnfc connection string")
	seedsArg := flag.String("seeds", "", "known keys as KEY@TRAILERBLOCK, comma separated (two required)")
	sector := flag.Int("sector", 0, "target sector to recover")
	keyTypeArg := flag.String("keytype", "A", "target key type, A or B")
	samples := flag.Int("samples", 3, "probe rounds per seed")
	verifyLimit := flag.Int("verify", 2000, "how many candidates to authenticate against the card")
	flag.Parse()

	seeds, err := parseSeeds(*seedsArg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "seeds: %v\n", err)
		os.Exit(2)
	}
	keyType := nfc.KeyTypeA
	if strings.EqualFold(*keyTypeArg, "B") {
		keyType = nfc.KeyTypeB
	}

	backend := libnfc.NewBackend()
	manager := device.NewManager(backend, func() nfc.Reader { return backend.NewReader() },
		nil, device.DefaultConfig())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := manager.Connect(ctx, *readerArg); err != nil {
		fmt.Fprintf(os.Stderr, "connect: %v\n", err)
		os.Exit(1)
	}
	defer manager.Shutdown()

	var card nfc.CardInfo
	if err := manager.WithReader(ctx, func(ctx context.Context, reader nfc.Reader) error {
		info, err := reader.CardInfo(ctx)
		card = info
		return err
	}); err != nil {
		fmt.Fprintf(os.Stderr, "card info: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("card: %x  atqa=%x sak=%02x\n", card.UID, card.ATQA, card.SAK)

	store := keys.NewStore()
	locator := runtimebundle.DefaultLocator()
	probe := workflow.NewNonceProbeService(manager)
	solver := workflow.NewStaticNestedService(manager, store,
		func(invocation attack.StaticNestedInvocation) attack.AttackEngine {
			return attack.NewStaticNestedEngine(locator, invocation)
		})
	backdoor := workflow.NewStaticNestedBackdoorService(manager, store,
		func(invocation attack.StaticNested1Invocation) attack.AttackEngine {
			return attack.NewStaticNested1Engine(locator, invocation)
		})
	backdoor.VerifyLimit = *verifyLimit
	service := workflow.NewStaticNestedAttackService(probe, solver)
	service.SetBackdoorSolver(backdoor)

	result, runErr := service.Run(ctx, workflow.StaticNestedAutoRequest{
		Card: card, Seeds: seeds, Sector: *sector, KeyType: keyType, Samples: *samples,
	}, func(event attack.AttackEvent) {
		fmt.Printf("  · %s\n", event.Message)
	})
	for index, pair := range result.Pairs {
		fmt.Printf("pair %d: nt=%08x ks=%08x\n", index+1, pair.Nonce, pair.Keystream)
	}
	for probeIndex, probed := range result.Probes {
		for sampleIndex, sample := range probed.Samples {
			fmt.Printf("raw probe %d sample %d: plain=%08x enc=%08x parity=%v next=%08x ks=%08x\n",
				probeIndex+1, sampleIndex+1, sample.Nonce, sample.EncryptedNonce,
				sample.EncryptedParity, sample.Next, sample.Keystream)
		}
	}
	fmt.Printf("candidates=%d verified=%d\n", len(result.Candidates), len(result.Verified))
	for _, key := range result.Verified {
		fmt.Printf("  sector %02d Key %s = %s\n", *sector, *keyTypeArg, describe(key))
	}
	fmt.Println("verdict:", result.Message)
	if runErr != nil {
		os.Exit(1)
	}
}

func parseSeeds(text string) ([]workflow.SeedKey, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("at least two KEY@BLOCK entries are required")
	}
	var seeds []workflow.SeedKey
	for _, entry := range strings.Split(text, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		parts := strings.Split(entry, "@")
		if len(parts) != 2 {
			return nil, fmt.Errorf("entry %q must look like KEY@BLOCK", entry)
		}
		key, err := parseKey(parts[0])
		if err != nil {
			return nil, err
		}
		block, err := strconv.Atoi(parts[1])
		if err != nil || block < 0 || block > 255 {
			return nil, fmt.Errorf("entry %q has an invalid block", entry)
		}
		seeds = append(seeds, workflow.SeedKey{Key: key, KeyType: nfc.KeyTypeA, Block: byte(block)})
	}
	if len(seeds) < 1 {
		return nil, fmt.Errorf("at least one known key is required to collect keystreams")
	}
	return seeds, nil
}

func parseKey(text string) (nfc.Key, error) {
	var key nfc.Key
	cleaned := strings.ToLower(strings.TrimSpace(text))
	if len(cleaned) != 12 {
		return key, fmt.Errorf("key %q must be 12 hex digits", text)
	}
	for index := 0; index < 6; index++ {
		value, err := strconv.ParseUint(cleaned[index*2:index*2+2], 16, 8)
		if err != nil {
			return key, fmt.Errorf("key %q is not hexadecimal", text)
		}
		key[index] = byte(value)
	}
	return key, nil
}

func describe(key nfc.Key) string {
	return strings.ToUpper(fmt.Sprintf("%012x", keyBytesToUint64(key)))
}

func keyBytesToUint64(key nfc.Key) uint64 {
	var value uint64
	for _, b := range key {
		value = value<<8 | uint64(b)
	}
	return value
}
