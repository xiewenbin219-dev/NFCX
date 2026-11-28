package workflow

import (
	"context"
	"encoding/hex"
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

	// CloudKeys is an optional large external dictionary (PCR532 ships one as
	// key.bin). It is tried after the core tier and bounded by CloudLimit,
	// because a scan must not brute-force millions of keys.
	CloudKeys *keys.CloudKeys

	// CloudLimit caps how many cloud keys are attempted (default
	// DefaultCloudLimit).
	CloudLimit int

	// CloudSlots caps how many unresolved slots the cloud tier walks before it
	// gives up and lets Nested take over (default DefaultCloudSlots).
	CloudSlots int

	// TimeBudget stops a scan that is taking too long and reports
	// BudgetExhausted so the caller can fall through to an attack.
	TimeBudget time.Duration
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

	// CloudIndex/CloudLimit let the GUI show "1234/800" instead of a frozen
	// counter while a dictionary pass grinds.
	CloudIndex int
	CloudLimit int
}

type KeyScanResult struct {
	Card      nfc.CardInfo
	Attempted int
	Matches   []KeyScanMatch
	Cancelled bool

	// NeedsAttack reports that no dictionary tier authenticated any sector, so
	// the caller should move on to Darkside/Nested.
	NeedsAttack bool

	// BudgetExhausted reports that the time budget stopped the scan early.
	BudgetExhausted bool

	// CloudAttempted counts how many cloud keys were tried.
	CloudAttempted int

	// CloudHits counts slots resolved by the cloud dictionary. Once it is
	// non-zero the caller is expected to stop dictionary work and let
	// Nested/StaticNested derive the remaining sectors from one known key.
	CloudHits int
}

// Scan phases reported through KeyScanProgress.Phase.
const (
	KeyScanPhaseCore     = "core"
	KeyScanPhaseCloud    = "cloud"
	KeyScanPhaseExtended = "extended"
)

// DefaultCloudLimit bounds a cloud dictionary pass.
//
// A *failed* authentication is not cheap: the tag simply stops answering, so the
// reader waits out its timeout. Measured on a CH340 PN532 at 115200 baud:
// ~80 ms per miss (12/s), i.e. 300 keys on one slot already costs ~25 s. Cards
// that use a dictionary key almost always hit within the first few hundred, so a
// small, bounded pass that bails to an attack is far better than a thorough one.
const DefaultCloudLimit = 300

// DefaultCloudSlots bounds how many unresolved slots the cloud tier may walk.
// One hit is enough: Nested derives every remaining sector from it.
const DefaultCloudSlots = 2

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

// scanCandidate is one key to try for a slot. RecordID is empty for keys that
// are not in the store yet (cloud dictionary entries).
type scanCandidate struct {
	key      nfc.Key
	recordID string
	source   keys.Source
}

// Scan authenticates each Key A/Key B slot using known candidates. Successful
// matches are committed to the store before progress is emitted, so cancellation
// never rolls back already confirmed work.
//
// Tiers run cheapest-and-most-likely first: shipped core defaults, then the
// optional cloud dictionary (bounded), then the extended list. A card that
// rejects everything is an attack target, not a dictionary target, so the scan
// stops instead of grinding.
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
	cloudLimit := request.CloudLimit
	if cloudLimit <= 0 {
		cloudLimit = DefaultCloudLimit
	}
	cloudSlots := request.CloudSlots
	if cloudSlots <= 0 {
		cloudSlots = DefaultCloudSlots
	}
	cardID := keys.CardID(request.Card)
	sectors, _ := layout.SectorCount()

	// Slots resolved by an earlier tier are never retried, and a key already
	// rejected for a slot is never retried by a later tier.
	done := make(map[scanSlot]struct{}, sectors*2)
	attempted := make(map[scanSlot]map[string]struct{}, sectors*2)
	tried := func(slot scanSlot, key nfc.Key) bool {
		set := attempted[slot]
		if set == nil {
			set = make(map[string]struct{}, 64)
			attempted[slot] = set
		}
		token := hex.EncodeToString(key[:])
		if _, exists := set[token]; exists {
			return true
		}
		set[token] = struct{}{}
		return false
	}
	deadline := time.Time{}
	if request.TimeBudget > 0 {
		deadline = time.Now().Add(request.TimeBudget)
	}

	err = s.devices.WithReader(ctx, func(operationCtx context.Context, reader nfc.Reader) error {
		coreSource := func(sector int, keyType nfc.KeyType) []scanCandidate {
			return storeCandidates(s.keys.CandidatesInTier(cardID, sector, keyType, false))
		}
		exhausted, passErr := s.scanPass(operationCtx, reader, request.Card, cardID, layout, sectors,
			KeyScanPhaseCore, coreSource, false, 0, done, tried, deadline, &result, emit)
		if passErr != nil {
			return passErr
		}
		if exhausted {
			result.BudgetExhausted = true
			return nil
		}
		if len(result.Matches) == 0 && request.CloudKeys == nil {
			result.NeedsAttack = true
			return nil
		}
		if request.CloudKeys != nil && request.CloudKeys.Len() > 0 {
			cloudSource := func(int, nfc.KeyType) []scanCandidate {
				return cloudCandidates(request.CloudKeys.Top(cloudLimit))
			}
			exhausted, passErr = s.scanPass(operationCtx, reader, request.Card, cardID, layout, sectors,
				KeyScanPhaseCloud, cloudSource, true, cloudSlots, done, tried, deadline, &result, emit)
			if passErr != nil {
				return passErr
			}
			if exhausted {
				result.BudgetExhausted = true
				return nil
			}
		}
		if len(result.Matches) == 0 {
			result.NeedsAttack = true
			return nil
		}
		if request.SkipExtendedDictionary || result.CloudHits > 0 {
			// One cloud key is enough: Nested/StaticNested derives the rest far
			// faster than grinding the extended list across every slot.
			return nil
		}
		extendedSource := func(sector int, keyType nfc.KeyType) []scanCandidate {
			return storeCandidates(s.keys.CandidatesInTier(cardID, sector, keyType, true))
		}
		exhausted, passErr = s.scanPass(operationCtx, reader, request.Card, cardID, layout, sectors,
			KeyScanPhaseExtended, extendedSource, false, 0, done, tried, deadline, &result, emit)
		if passErr != nil {
			return passErr
		}
		if exhausted {
			result.BudgetExhausted = true
		}
		return nil
	})
	if errors.Is(err, context.Canceled) || errors.Is(err, nfc.ErrCanceled) {
		result.Cancelled = true
	}
	if len(result.Matches) == 0 && err == nil {
		result.NeedsAttack = true
	}
	return result, err
}

func storeCandidates(records []keys.Record) []scanCandidate {
	out := make([]scanCandidate, 0, len(records))
	for _, record := range records {
		source := keys.SourceUserInput
		if len(record.Sources) != 0 {
			source = record.Sources[0]
		}
		out = append(out, scanCandidate{key: record.Value, recordID: record.ID, source: source})
	}
	return out
}

func cloudCandidates(list []nfc.Key) []scanCandidate {
	out := make([]scanCandidate, 0, len(list))
	for _, key := range list {
		out = append(out, scanCandidate{key: key, source: keys.SourceFileImport})
	}
	return out
}

// scanPass walks every unresolved slot with the candidates of one tier. It
// returns exhausted=true when the time budget stopped it.
func (s *KeyScanService) scanPass(
	ctx context.Context,
	reader nfc.Reader,
	card nfc.CardInfo,
	cardID string,
	layout mifare.Layout,
	sectors int,
	phase string,
	source func(sector int, keyType nfc.KeyType) []scanCandidate,
	stopOnHit bool,
	slotBudget int,
	done map[scanSlot]struct{},
	tried func(scanSlot, nfc.Key) bool,
	deadline time.Time,
	result *KeyScanResult,
	emit func(KeyScanProgress),
) (bool, error) {
	// A dictionary pass emits once per authentication, which floods the Wails
	// bridge (tens of thousands of events) and makes the GUI look frozen. Emit
	// at most every progressInterval, but always emit matches immediately.
	const progressInterval = 150 * time.Millisecond
	lastEmit := time.Time{}
	emitThrottled := func(progress KeyScanProgress, force bool) {
		if !force && time.Since(lastEmit) < progressInterval {
			return
		}
		lastEmit = time.Now()
		emit(progress)
	}
	hit := false
	slotsWalked := 0
	for sector := 0; sector < sectors; sector++ {
		if stopOnHit && hit {
			return false, nil
		}
		block, blockErr := layout.FirstBlock(sector)
		if blockErr != nil {
			continue
		}
		// One card selection per sector instead of one per candidate: a
		// selection is a full anticollision round trip and dominated scan cost.
		if err := selectExpectedCard(ctx, reader, card); err != nil {
			return false, err
		}
		for _, keyType := range []nfc.KeyType{nfc.KeyTypeA, nfc.KeyTypeB} {
			slot := scanSlot{sector: sector, keyType: keyType}
			if _, resolved := done[slot]; resolved {
				continue
			}
			if slotBudget > 0 && slotsWalked >= slotBudget {
				return false, nil
			}
			list := source(sector, keyType)
			walked := false
			for candidateIndex, candidate := range list {
				walked = true
				if err := ctx.Err(); err != nil {
					return false, err
				}
				if !deadline.IsZero() && time.Now().After(deadline) {
					return true, nil
				}
				if tried(slot, candidate.key) {
					continue
				}
				result.Attempted++
				if phase == KeyScanPhaseCloud {
					result.CloudAttempted++
				}
				authErr := reader.Authenticate(ctx, byte(block), keyType, candidate.key)
				progress := KeyScanProgress{
					Sector: sector, KeyType: keyType, Attempted: result.Attempted,
					Found: len(result.Matches), KeyID: candidate.recordID,
					Source: candidate.source, Phase: phase,
				}
				if phase == KeyScanPhaseCloud {
					progress.CloudIndex = candidateIndex + 1
					progress.CloudLimit = len(list)
				}
				if authErr == nil {
					recordID, verifyErr := s.acceptKey(cardID, sector, keyType, candidate)
					if verifyErr != nil {
						return false, verifyErr
					}
					result.Matches = append(result.Matches, KeyScanMatch{
						Sector: sector, KeyType: keyType, KeyID: recordID,
						Source: candidate.source, VerifiedAt: s.verifiedAt(),
					})
					progress.KeyID = recordID
					progress.Matched = true
					progress.Found = len(result.Matches)
					done[slot] = struct{}{}
					if phase == KeyScanPhaseCloud {
						result.CloudHits++
					}
					hit = true
					emitThrottled(progress, true)
					break
				}
				emitThrottled(progress, false)
				if errors.Is(authErr, nfc.ErrAuthenticationFailed) {
					continue
				}
				// The card may have been moved or the reader reset: re-select
				// once and retry this candidate before failing the scan.
				if err := selectExpectedCard(ctx, reader, card); err != nil {
					return false, err
				}
				if retryErr := reader.Authenticate(ctx, byte(block), keyType, candidate.key); retryErr != nil {
					return false, retryErr
				}
			}
			if walked {
				slotsWalked++
			}
		}
	}
	return false, nil
}

// acceptKey stores a successful key (adding cloud entries on the fly) and marks
// the slot verified.
func (s *KeyScanService) acceptKey(cardID string, sector int, keyType nfc.KeyType, candidate scanCandidate) (string, error) {
	recordID := candidate.recordID
	if recordID == "" {
		record, _, err := s.keys.Add(candidate.key, keys.SourceFileImport)
		if err != nil {
			return "", err
		}
		recordID = record.ID
	}
	if err := s.keys.Verify(cardID, sector, keyType, recordID); err != nil {
		return "", err
	}
	return recordID, nil
}

func (s *KeyScanService) verifiedAt() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now().UTC()
}
