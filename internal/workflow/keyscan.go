package workflow

import (
	"context"
	"errors"
	"time"

	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/mifare"
	"github.com/BennyThink/NFCX/internal/nfc"
)

type KeyScanRequest struct {
	Card nfc.CardInfo

	// SkipExtendedDictionary stops after the core tier even when it did match
	// some sectors.
	SkipExtendedDictionary bool
}

type KeyScanMatch struct {
	Sector     int
	KeyType    nfc.KeyType
	KeyID      string
	Source     keys.Source
	VerifiedAt time.Time
}

type KeyScanProgress struct {
	Sector    int
	KeyType   nfc.KeyType
	Attempted int
	Found     int
	KeyID     string
	Source    keys.Source
	Matched   bool
	Phase     string
}

type KeyScanResult struct {
	Card      nfc.CardInfo
	Attempted int
	Matches   []KeyScanMatch
	Cancelled bool

	// NeedsAttack reports that the core dictionary missed every sector, so the
	// extended list was skipped and the caller should move on to an attack.
	NeedsAttack bool
}

// Scan phases reported through KeyScanProgress.Phase.
const (
	KeyScanPhaseCore     = "core"
	KeyScanPhaseExtended = "extended"
)

// scanSlot identifies one authenticatable slot on the card.
type scanSlot struct {
	sector  int
	keyType nfc.KeyType
}

type KeyScanService struct {
	devices ReaderExecutor
	keys    *keys.Store
	now     func() time.Time
}

func NewKeyScanService(devices ReaderExecutor, store *keys.Store) *KeyScanService {
	return &KeyScanService{devices: devices, keys: store, now: func() time.Time { return time.Now().UTC() }}
}

// Scan authenticates each Key A/Key B slot using known candidates. Successful
// matches are committed to the store before progress is emitted, so cancellation
// never rolls back already confirmed work.
//
// The scan runs the core dictionary first and stops entirely when it matches
// nothing: every candidate costs a full authentication round trip, so a card
// that rejects the whole core tier is an attack target, not a dictionary target.
func (s *KeyScanService) Scan(ctx context.Context, request KeyScanRequest, emit func(KeyScanProgress)) (KeyScanResult, error) {
	request.Card = request.Card.Clone()
	result := KeyScanResult{Card: request.Card.Clone()}
	if s == nil || s.devices == nil || s.keys == nil {
		return result, nfc.NewError("scan keys", nfc.CodeNotOpen, "device manager or key store is unavailable", nil)
	}
	layout, err := layoutForCard(request.Card)
	if err != nil {
		return result, nfc.NewError("scan keys", nfc.CodeUnsupported, "card is not MIFARE Classic 1K/4K", err)
	}
	if emit == nil {
		emit = func(KeyScanProgress) {}
	}
	cardID := keys.CardID(request.Card)
	sectors, _ := layout.SectorCount()
	// Slots resolved by the core pass are never retried in the extended pass:
	// each retry would be a guaranteed authentication failure.
	done := make(map[scanSlot]struct{}, sectors*2)
	attempted := make(map[scanSlot]map[string]struct{}, sectors*2)

	err = s.devices.WithReader(ctx, func(operationCtx context.Context, reader nfc.Reader) error {
		if passErr := s.scanPass(operationCtx, reader, request.Card, cardID, layout, sectors, false, done, attempted, &result, emit); passErr != nil {
			return passErr
		}
		if len(result.Matches) == 0 {
			result.NeedsAttack = true
			return nil
		}
		if request.SkipExtendedDictionary {
			return nil
		}
		return s.scanPass(operationCtx, reader, request.Card, cardID, layout, sectors, true, done, attempted, &result, emit)
	})
	if errors.Is(err, context.Canceled) || errors.Is(err, nfc.ErrCanceled) {
		result.Cancelled = true
	}
	if len(result.Matches) == 0 {
		result.NeedsAttack = true
	}
	return result, err
}

func (s *KeyScanService) scanPass(
	ctx context.Context,
	reader nfc.Reader,
	card nfc.CardInfo,
	cardID string,
	layout mifare.Layout,
	sectors int,
	extended bool,
	done map[scanSlot]struct{},
	attempted map[scanSlot]map[string]struct{},
	result *KeyScanResult,
	emit func(KeyScanProgress),
) error {
	phase := KeyScanPhaseCore
	if extended {
		phase = KeyScanPhaseExtended
	}
	for sector := 0; sector < sectors; sector++ {
		block, blockErr := layout.FirstBlock(sector)
		if blockErr != nil {
			continue
		}
		// One card selection per sector instead of one per candidate: a
		// selection is a full anticollision round trip and dominated scan cost.
		if err := selectExpectedCard(ctx, reader, card); err != nil {
			return err
		}
		for _, keyType := range []nfc.KeyType{nfc.KeyTypeA, nfc.KeyTypeB} {
			slot := scanSlot{sector: sector, keyType: keyType}
			if _, resolved := done[slot]; resolved {
				continue
			}
			tried := attempted[slot]
			if tried == nil {
				tried = make(map[string]struct{}, 64)
				attempted[slot] = tried
			}
			for _, candidate := range s.keys.CandidatesInTier(cardID, sector, keyType, extended) {
				if _, already := tried[candidate.ID]; already {
					continue
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				tried[candidate.ID] = struct{}{}
				result.Attempted++
				authErr := reader.Authenticate(ctx, byte(block), keyType, candidate.Value)
				progress := KeyScanProgress{
					Sector: sector, KeyType: keyType, Attempted: result.Attempted,
					Found: len(result.Matches), KeyID: candidate.ID, Phase: phase,
				}
				if authErr == nil {
					if err := s.keys.Verify(cardID, sector, keyType, candidate.ID); err != nil {
						return err
					}
					verifiedAt := time.Now().UTC()
					if s.now != nil {
						verifiedAt = s.now()
					}
					if len(candidate.Sources) != 0 {
						progress.Source = candidate.Sources[0]
					}
					result.Matches = append(result.Matches, KeyScanMatch{
						Sector: sector, KeyType: keyType, KeyID: candidate.ID,
						Source: progress.Source, VerifiedAt: verifiedAt,
					})
					progress.Matched = true
					progress.Found = len(result.Matches)
					done[slot] = struct{}{}
					emit(progress)
					break
				}
				emit(progress)
				if errors.Is(authErr, nfc.ErrAuthenticationFailed) {
					continue
				}
				// The card may have been moved or the reader reset: re-select
				// once and retry this candidate before failing the scan.
				if err := selectExpectedCard(ctx, reader, card); err != nil {
					return err
				}
				if retryErr := reader.Authenticate(ctx, byte(block), keyType, candidate.Value); retryErr != nil {
					return retryErr
				}
			}
		}
	}
	return nil
}
