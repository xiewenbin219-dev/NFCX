package app

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/workflow"
)

// StaticNestedSeedDTO is one known key the collection step can use.
type StaticNestedSeedDTO struct {
	// Key is 12 hex digits.
	Key string
	// Block is any block of that sector.
	Block int
}

// RecoverStaticNestedRequestDTO drives the third-generation card flow.
type RecoverStaticNestedRequestDTO struct {
	Seeds []StaticNestedSeedDTO
	// Sector is the sector whose key is unknown.
	Sector int
	// KeyType is "A" or "B".
	KeyType string
	// Samples is how many probe rounds to run.
	Samples int
}

// RecoverStaticNestedResultDTO reports what was collected and recovered.
type RecoverStaticNestedResultDTO struct {
	Pairs      int      `json:"pairs"`
	Nonces     []string `json:"nonces"`
	Candidates int      `json:"candidates"`
	Keys       []string `json:"keys"`
	Verified   []string `json:"verified"`
	Message    string   `json:"message"`
}

// RecoverStaticNested runs collect → solve → verify for a static-nonce card.
func (s *Service) RecoverStaticNestedAuto(request RecoverStaticNestedRequestDTO) (RecoverStaticNestedResultDTO, error) {
	if s.staticAttack == nil {
		return RecoverStaticNestedResultDTO{}, fmt.Errorf("static nested attack is not configured")
	}
	snapshot := s.deviceManager.Snapshot()
	if snapshot.Card == nil {
		return RecoverStaticNestedResultDTO{}, ErrStaticNestedCard
	}
	card := snapshot.Card.Clone()
	seeds := make([]workflow.SeedKey, 0, len(request.Seeds))
	for _, seed := range request.Seeds {
		key, err := parseHexKey(seed.Key)
		if err != nil {
			return RecoverStaticNestedResultDTO{}, err
		}
		keyType := nfc.KeyTypeA
		if strings.EqualFold(request.KeyType, "B") {
			keyType = nfc.KeyTypeB
		}
		seeds = append(seeds, workflow.SeedKey{Key: key, KeyType: keyType, Block: byte(seed.Block)})
	}
	keyType := nfc.KeyTypeA
	if strings.EqualFold(request.KeyType, "B") {
		keyType = nfc.KeyTypeB
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	result, err := s.staticAttack.Run(ctx, workflow.StaticNestedAutoRequest{
		Card: card, Seeds: seeds, Sector: request.Sector, KeyType: keyType, Samples: request.Samples,
	}, func(event attack.AttackEvent) {
		if event.Message != "" {
			s.emitter.Emit(KeyCatalogEventName, keyDTOs(s.keyStore))
		}
	})
	out := RecoverStaticNestedResultDTO{
		Pairs:      len(result.Pairs),
		Candidates: len(result.Candidates),
		Message:    result.Message,
	}
	for _, pair := range result.Pairs {
		out.Nonces = append(out.Nonces, fmt.Sprintf("%08X/%08X", pair.Nonce, pair.Keystream))
	}
	for _, key := range result.Candidates {
		out.Keys = append(out.Keys, fmt.Sprintf("%012X", keyToUint64(key)))
	}
	for _, key := range result.Verified {
		out.Verified = append(out.Verified, fmt.Sprintf("%012X", keyToUint64(key)))
	}
	return out, err
}

// CaptureTracesResultDTO reports what the emulated card saw.
type CaptureTracesResultDTO struct {
	Traces  []string `json:"traces"`
	Message string   `json:"message"`
}

// CaptureCardTraces emulates a card so a real reader authenticates against it and
// records each exchange for mfkey32.
func (s *Service) CaptureCardTraces(uid string, wanted int, timeoutSeconds int) (CaptureTracesResultDTO, error) {
	if s.targetCapture == nil {
		return CaptureTracesResultDTO{}, fmt.Errorf("card emulation is not configured")
	}
	parsed, err := parseHexKey(uid)
	if err != nil {
		return CaptureTracesResultDTO{}, fmt.Errorf("uid: %w", err)
	}
	timeout := time.Duration(timeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout+time.Minute)
	defer cancel()
	result, err := s.targetCapture.Capture(ctx, workflow.TraceRequest{
		UID: parsed[:4], Wanted: wanted, Timeout: timeout, PerRead: 5 * time.Second,
	})
	out := CaptureTracesResultDTO{Message: result.Message}
	for _, trace := range result.Traces {
		out.Traces = append(out.Traces, trace.TraceArgument())
	}
	return out, err
}

func parseHexKey(text string) (nfc.Key, error) {
	var key nfc.Key
	cleaned := strings.ToLower(strings.TrimSpace(text))
	if len(cleaned) != 12 {
		return key, fmt.Errorf("key %q must be 12 hex digits", text)
	}
	raw, err := hex.DecodeString(cleaned)
	if err != nil {
		return key, fmt.Errorf("key %q is not hexadecimal", text)
	}
	copy(key[:], raw)
	return key, nil
}

func keyToUint64(key nfc.Key) uint64 {
	var value uint64
	for _, b := range key {
		value = value<<8 | uint64(b)
	}
	return value
}
