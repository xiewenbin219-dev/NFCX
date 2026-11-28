package workflow

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// CloudKeyLookup is the per-UID key service NFCX talks to. It is an interface so
// the workflow can be tested without the network and so a user can point NFCX at
// a different endpoint.
type CloudKeyLookup interface {
	LookupKeys(ctx context.Context, uid []byte) ([]nfc.Key, error)
}

// CloudKeyService asks the service what it knows about one card.
//
// This is PCR532's fastest path: the app posts the UID and gets back the keys
// somebody already recovered for that card. NFCX does the same, with one rule the
// app does not follow — every returned key is verified against the card before it
// is stored, so a stale server record can never poison the key store.
type CloudKeyService struct {
	lookup  CloudKeyLookup
	timeout time.Duration
}

// NewCloudKeyService wraps a lookup client. A nil lookup disables the feature.
func NewCloudKeyService(lookup CloudKeyLookup) *CloudKeyService {
	return &CloudKeyService{lookup: lookup, timeout: 20 * time.Second}
}

// CloudKeyResult reports what the service returned for one card.
type CloudKeyResult struct {
	UID      string
	Keys     []nfc.Key
	Duration time.Duration
	// Message is a human readable summary for the progress console.
	Message string
}

// Lookup queries the service for the keys of one card.
func (s *CloudKeyService) Lookup(ctx context.Context, card nfc.CardInfo) (CloudKeyResult, error) {
	if s == nil || s.lookup == nil {
		return CloudKeyResult{}, errors.New("cloud key service is not configured")
	}
	if len(card.UID) < 4 {
		return CloudKeyResult{}, fmt.Errorf("cloud: card UID has %d bytes, need at least 4", len(card.UID))
	}
	timeout := s.timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	lookupCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	list, err := s.lookup.LookupKeys(lookupCtx, card.UID)
	elapsed := time.Since(start)
	if err != nil {
		return CloudKeyResult{UID: formatUIDTail(card.UID), Duration: elapsed}, err
	}
	result := CloudKeyResult{UID: formatUIDTail(card.UID), Keys: list, Duration: elapsed}
	if len(list) == 0 {
		result.Message = fmt.Sprintf("云端密钥查询：该卡无记录（%.1fs），继续按字典与攻击流程执行", elapsed.Seconds())
	} else {
		result.Message = fmt.Sprintf("云端密钥查询：返回 %d 把候选密钥（%.1fs），正在用真卡验证", len(list), elapsed.Seconds())
	}
	return result, nil
}

// Dictionary wraps the returned keys so the ordinary scan can try them.
func (r CloudKeyResult) Dictionary() *keys.CloudKeys {
	if len(r.Keys) == 0 {
		return nil
	}
	return keys.NewCloudKeysFromList(r.Keys)
}

// formatUIDTail renders the four bytes the service keys on.
func formatUIDTail(uid []byte) string {
	tail := uid
	if len(uid) > 4 {
		tail = uid[len(uid)-4:]
	}
	return strings.ToUpper(hex.EncodeToString(tail))
}
