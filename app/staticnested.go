package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
	"github.com/BennyThink/NFCX/internal/workflow"
)

// StaticNestedRecoverRequestDTO carries captured nonce material and the slot to
// prove the recovered key against.
//
// Nonces accepts either one line of five fields (uid nt1 ks1 nt2 ks2) or two
// lines of three fields (uid nt ks), values in 32-bit hex with optional 0x.
type StaticNestedRecoverRequestDTO struct {
	Nonces  string `json:"nonces"`
	Sector  int    `json:"sector"`
	KeyType string `json:"keyType"`
}

// StaticNestedRecoverResultDTO reports candidates and the verified key.
type StaticNestedRecoverResultDTO struct {
	Candidates []string `json:"candidates"`
	Verified   []string `json:"verified"`
	Attempted  int      `json:"attempted"`
	Sector     int      `json:"sector"`
	KeyType    string   `json:"keyType"`
	Keys       []KeyDTO `json:"keys"`
}

// ErrStaticNestedCard reports a missing or mismatched card.
var ErrStaticNestedCard = errors.New("static nested recovery requires the target card to be present")

// RecoverStaticNested solves captured static nonces and verifies the result
// against the connected card. Everything the solver reports is treated as a
// candidate only: a key reaches the store after a real authentication.
func (s *Service) RecoverStaticNested(request StaticNestedRecoverRequestDTO) (StaticNestedRecoverResultDTO, error) {
	var result StaticNestedRecoverResultDTO
	if s == nil || s.staticNested == nil {
		return result, errors.New("static nested recovery is not configured")
	}
	snapshot := s.deviceManager.Snapshot()
	if snapshot.Card == nil {
		return result, ErrStaticNestedCard
	}
	card := snapshot.Card.Clone()
	parsedCard, pairs, err := attack.ParseStaticNestedInput(request.Nonces)
	if err != nil {
		return result, err
	}
	// The captured nonces must belong to the card in the field: a UID mismatch
	// means the material was captured from a different card.
	if len(parsedCard.UID) != len(card.UID) || !equalBytes(parsedCard.UID, card.UID) {
		return result, fmt.Errorf("captured nonce UID %X does not match the present card %X", parsedCard.UID, card.UID)
	}
	keyType := nfc.KeyTypeA
	switch strings.ToUpper(strings.TrimSpace(request.KeyType)) {
	case "", "A":
		keyType = nfc.KeyTypeA
	case "B":
		keyType = nfc.KeyTypeB
	default:
		return result, fmt.Errorf("key type must be A or B, got %q", request.KeyType)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	recovered, err := s.staticNested.Recover(ctx, workflow.StaticNestedRequest{
		Card: card, Pairs: pairs, Sector: request.Sector, KeyType: keyType,
	}, func(event attack.AttackEvent) {
		if event.Message != "" {
			s.emitter.Emit(TaskEventName, TaskEventDetailDTO{
				Kind: "static_nested", Type: TaskEventProgress, Message: event.Message,
				Engine: event.Engine, Phase: string(workflow.KeyRecoveryHardnested),
			})
		}
	})
	result.Sector = request.Sector
	result.KeyType = map[nfc.KeyType]string{nfc.KeyTypeA: "A", nfc.KeyTypeB: "B"}[keyType]
	result.Attempted = recovered.Attempted
	for _, key := range recovered.Candidates {
		result.Candidates = append(result.Candidates, hexKey(key))
	}
	for _, key := range recovered.Verified {
		result.Verified = append(result.Verified, hexKey(key))
	}
	// Publish the refreshed key state to the GUI.
	s.emitter.Emit(KeyEventName, sectorKeyDTOs(s.keyStore, &card))
	s.emitter.Emit(KeyCatalogEventName, keyDTOs(s.keyStore))
	result.Keys = keyDTOs(s.keyStore)
	if len(result.Verified) == 0 {
		return result, errors.New("no candidate authenticated against the card")
	}
	if err := s.persistKeys(); err != nil {
		return result, err
	}
	return result, nil
}

func hexKey(key nfc.Key) string {
	const digits = "0123456789ABCDEF"
	out := make([]byte, 0, len(key)*2)
	for _, value := range key {
		out = append(out, digits[value>>4], digits[value&0x0f])
	}
	return string(out)
}

func equalBytes(left, right []byte) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// StaticNestedStatusDTO reports solver availability for diagnostics and the UI.
type StaticNestedStatusDTO struct {
	Available bool   `json:"available"`
	Path      string `json:"path,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

// StaticNestedStatus resolves the bundled solver.
func (s *Service) StaticNestedStatus() StaticNestedStatusDTO {
	path, err := attack.StaticNestedPath(s.mfocLocator)
	if err != nil {
		return StaticNestedStatusDTO{Detail: err.Error()}
	}
	return StaticNestedStatusDTO{Available: true, Path: path}
}
