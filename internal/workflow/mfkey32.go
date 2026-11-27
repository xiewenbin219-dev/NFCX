package workflow

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// Mfkey32Request carries one reader-side authentication capture.
type Mfkey32Request struct {
	// Card is the card the trace belongs to. When its UID does not match the
	// trace UID the key is still solved, but verification is skipped.
	Card nfc.CardInfo
	// Trace is the parsed capture.
	Trace attack.Mfkey32Trace
	// Sector and KeyType select which slot to prove the key against.
	Sector  int
	KeyType nfc.KeyType
	// SkipVerify solves offline only (no reader needed).
	SkipVerify bool
	Timeout    time.Duration
}

// Mfkey32Result reports the recovered key and whether it authenticated.
type Mfkey32Result struct {
	Card    nfc.CardInfo
	Key     nfc.Key
	Matched bool
	Sector  int
	KeyType nfc.KeyType
	KeyID   string
	// Detail explains why verification was skipped or failed.
	Detail string
}

// Mfkey32Service runs the offline mfkey32/mfkey32v2 solvers and, when a card is
// present, proves the recovered key before writing it to the store. A solver
// collision therefore cannot pollute the key database.
type Mfkey32Service struct {
	devices ReaderExecutor
	keys    *keys.Store
	factory Mfkey32EngineFactory
}

// Mfkey32EngineFactory builds a solver bound to one trace.
type Mfkey32EngineFactory func(trace attack.Mfkey32Trace) attack.AttackEngine

// NewMfkey32Service wires the solver factory and the verification reader.
func NewMfkey32Service(devices ReaderExecutor, store *keys.Store, factory Mfkey32EngineFactory) *Mfkey32Service {
	return &Mfkey32Service{devices: devices, keys: store, factory: factory}
}

// Recover solves the trace and verifies the key when possible.
func (s *Mfkey32Service) Recover(ctx context.Context, request Mfkey32Request, emit func(attack.AttackEvent)) (Mfkey32Result, error) {
	result := Mfkey32Result{Card: request.Card.Clone(), Sector: request.Sector, KeyType: request.KeyType}
	if s == nil || s.keys == nil || s.factory == nil {
		return result, errors.New("mfkey32 service is not configured")
	}
	engine := s.factory(request.Trace)
	run, err := engine.Run(ctx, attack.AttackRequest{Timeout: request.Timeout}, emit)
	if err != nil {
		return result, err
	}
	if len(run.Keys) == 0 {
		return result, errors.New("solver returned no key")
	}
	result.Key = run.Keys[0]
	if request.SkipVerify || s.devices == nil {
		result.Detail = "solved offline; not verified against a card"
		return result, nil
	}
	if uid, uidErr := uidWord(request.Card); uidErr != nil || uid != request.Trace.UID {
		result.Detail = "card UID does not match the trace; key was not written"
		return result, nil
	}
	layout, layoutErr := layoutForCard(request.Card)
	if layoutErr != nil {
		result.Detail = "card layout is unsupported; key was not written"
		return result, nil
	}
	block, blockErr := layout.FirstBlock(request.Sector)
	if blockErr != nil {
		result.Detail = "sector is out of range for this card; key was not written"
		return result, nil
	}
	verifyErr := s.devices.WithReader(ctx, func(operationCtx context.Context, reader nfc.Reader) error {
		if err := selectExpectedCard(operationCtx, reader, request.Card); err != nil {
			return err
		}
		return reader.Authenticate(operationCtx, byte(block), request.KeyType, result.Key)
	})
	if verifyErr != nil {
		if errors.Is(verifyErr, nfc.ErrAuthenticationFailed) {
			result.Detail = "recovered key did not authenticate; not written"
			return result, nil
		}
		return result, fmt.Errorf("verify recovered key: %w", verifyErr)
	}
	record, _, addErr := s.keys.Add(result.Key, keys.SourceFileImport)
	if addErr != nil {
		return result, addErr
	}
	if verifyRecordErr := s.keys.Verify(keys.CardID(request.Card), request.Sector, request.KeyType, record.ID); verifyRecordErr != nil {
		return result, verifyRecordErr
	}
	result.Matched = true
	result.KeyID = record.ID
	result.Detail = "recovered key authenticated and was stored"
	return result, nil
}

// uidWord packs the four UID bytes mfkey32 works with.
func uidWord(card nfc.CardInfo) (uint32, error) {
	if len(card.UID) < 4 {
		return 0, errors.New("card UID is shorter than four bytes")
	}
	return uint32(card.UID[0])<<24 | uint32(card.UID[1])<<16 | uint32(card.UID[2])<<8 | uint32(card.UID[3]), nil
}
