package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
	runtimebundle "github.com/BennyThink/NFCX/internal/runtime"
	"github.com/BennyThink/NFCX/internal/workflow"
)

// Mfkey32RecoverRequestDTO carries one reader-side capture. Trace accepts
// either six words (uid nt nr0 ar0 nr1 ar1) or seven (uid nt0 nr0 ar0 nt1 nr1
// ar1), whitespace/comma separated, with optional 0x prefixes, or "key=value"
// pairs - the same shapes PCR532's instant mode feeds its solver.
type Mfkey32RecoverRequestDTO struct {
	Trace      string `json:"trace"`
	Sector     int    `json:"sector"`
	KeyType    string `json:"keyType"`
	SkipVerify bool   `json:"skipVerify"`
}

// Mfkey32RecoverResultDTO reports the recovered key and its verification state.
type Mfkey32RecoverResultDTO struct {
	Key      string   `json:"key"`
	Matched  bool     `json:"matched"`
	Detail   string   `json:"detail"`
	Sector   int      `json:"sector"`
	KeyType  string   `json:"keyType"`
	Keys     []KeyDTO `json:"keys"`
	Variant  string   `json:"variant"`
	Duration float64  `json:"durationSeconds"`
}

// ErrMfkey32Trace reports malformed trace material.
var ErrMfkey32Trace = errors.New("mfkey32 trace is invalid")

// RecoverMfkey32 solves a reader-authentication capture and, when the target
// card is present, proves the key before storing it.
func (s *Service) RecoverMfkey32(request Mfkey32RecoverRequestDTO) (Mfkey32RecoverResultDTO, error) {
	var result Mfkey32RecoverResultDTO
	if s == nil || s.mfkey32 == nil {
		return result, errors.New("mfkey32 recovery is not configured")
	}
	trace, err := attack.ParseMfkey32Input(request.Trace)
	if err != nil {
		return result, fmt.Errorf("%w: %v", ErrMfkey32Trace, err)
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
	var card nfc.CardInfo
	if snapshot := s.deviceManager.Snapshot(); snapshot.Card != nil {
		card = snapshot.Card.Clone()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	recovered, err := s.mfkey32.Recover(ctx, workflow.Mfkey32Request{
		Card: card, Trace: trace, Sector: request.Sector, KeyType: keyType,
		SkipVerify: request.SkipVerify,
	}, func(event attack.AttackEvent) {
		if event.Message != "" {
			s.emitter.Emit(TaskEventName, TaskEventDetailDTO{
				Kind: "mfkey32", Type: TaskEventProgress, Message: event.Message, Engine: event.Engine,
			})
		}
	})
	result.Sector = request.Sector
	result.KeyType = map[nfc.KeyType]string{nfc.KeyTypeA: "A", nfc.KeyTypeB: "B"}[keyType]
	result.Variant = string(trace.Variant)
	result.Key = hexKey(recovered.Key)
	result.Matched = recovered.Matched
	result.Detail = recovered.Detail
	if recovered.Matched {
		s.emitter.Emit(KeyEventName, sectorKeyDTOs(s.keyStore, &card))
		s.emitter.Emit(KeyCatalogEventName, keyDTOs(s.keyStore))
		if persistErr := s.persistKeys(); persistErr != nil {
			return result, persistErr
		}
	}
	result.Keys = keyDTOs(s.keyStore)
	if err != nil {
		return result, err
	}
	return result, nil
}

// Mfkey32Status reports whether the bundled solvers can run.
func (s *Service) Mfkey32Status() ExternalEngineStatusDTO {
	locator := runtimebundle.DefaultLocator()
	path, err := attack.Mfkey32Path(locator, attack.Mfkey32Classic)
	if err != nil {
		return ExternalEngineStatusDTO{ID: "mfkey32", Available: false, Detail: err.Error()}
	}
	moebius, moebiusErr := attack.Mfkey32Path(locator, attack.Mfkey32Moebius)
	detail := "mfkey32 " + path
	if moebiusErr == nil {
		detail += "; mfkey32v2 " + moebius
	}
	return ExternalEngineStatusDTO{ID: "mfkey32", Available: true, Detail: detail}
}
