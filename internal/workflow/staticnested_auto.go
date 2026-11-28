package workflow

import (
	"context"
	"errors"
	"fmt"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// SeedKey is one key we already know for the card, together with the sector it
// belongs to. Two seeds with different key material are what the static-nonce
// solver needs: it compares the keystream two different keys produce for the very
// same tag nonce.
type SeedKey struct {
	Key     nfc.Key
	KeyType nfc.KeyType
	// Block is any block of that sector; the probe sends its trailer.
	Block byte
}

// StaticNestedAutoRequest drives collection followed by solving.
type StaticNestedAutoRequest struct {
	Card nfc.CardInfo
	// Seeds are known keys. At least two are required.
	Seeds []SeedKey
	// Sector is the target sector whose key is unknown.
	Sector int
	// KeyType is which key of the target sector to recover.
	KeyType nfc.KeyType
	// Samples is how many rounds each seed runs; the first usable sample is used.
	Samples int
}

// StaticNestedAutoResult reports what was collected and what the solver found.
type StaticNestedAutoResult struct {
	Card       nfc.CardInfo
	Pairs      []attack.StaticNestedPair
	Probes     []attack.NonceProbeResult
	Candidates []nfc.Key
	Verified   []nfc.Key
	Message    string
}

// NonceCollector is the part of the probe this service needs: one call gathers
// nonce/keystream pairs for the card in front of the reader.
type NonceCollector interface {
	Probe(ctx context.Context, request NonceProbeRequest) (attack.NonceProbeResult, error)
}

// StaticNestedAttackService connects the on-card nonce probe to the offline
// static-nonce solver. Before this existed the pieces were separate: the probe
// could measure a card, and the solver could consume pairs, but nothing turned
// one into the other.
type StaticNestedAttackService struct {
	probe NonceCollector
	solve *StaticNestedService
	// backdoor solves the static-encrypted-nonce case from a single captured
	// trace; it is optional.
	backdoor *StaticNestedBackdoorService
}

// SetBackdoorSolver attaches the backdoored-nested solver.
func (s *StaticNestedAttackService) SetBackdoorSolver(service *StaticNestedBackdoorService) {
	s.backdoor = service
}

// NewStaticNestedAttackService wires the probe and the solver together.
func NewStaticNestedAttackService(probe NonceCollector, solve *StaticNestedService) *StaticNestedAttackService {
	return &StaticNestedAttackService{probe: probe, solve: solve}
}

// Run collects one (nonce, keystream) pair per seed key, then solves and verifies.
func (s *StaticNestedAttackService) Run(ctx context.Context, request StaticNestedAutoRequest, emit func(attack.AttackEvent)) (StaticNestedAutoResult, error) {
	result := StaticNestedAutoResult{Card: request.Card.Clone()}
	if s == nil || s.probe == nil || s.solve == nil {
		return result, errors.New("static nested attack service is not configured")
	}
	if len(request.Seeds) < 1 {
		return result, errors.New("static nested attack needs a known key to collect keystreams")
	}
	samples := request.Samples
	if samples <= 0 {
		samples = 3
	}

	note := func(message string) {
		if emit != nil {
			emit(attack.AttackEvent{Engine: "staticnested", State: attack.StateStarting, Message: message})
		}
	}

	// The solver wants two (nonce, keystream) pairs for the SAME key, taken from
	// two authentications that produced different nonces (upstream vector
	// `staticnested_2nt 461dce03 7eef3586 ffb02eda 322bc14d ffc875ca`). One seed is
	// therefore enough: collect until we have two distinct nonces.
	seed := request.Seeds[0]
	note(fmt.Sprintf("collecting nonce/keystream with sector %d %s key %s",
		seed.Block/4, keyTypeName(seed.KeyType), describeKey(seed.Key)))
	probed, err := s.probe.Probe(ctx, NonceProbeRequest{
		Key: seed.Key, KeyType: seed.KeyType, Block: seed.Block, Samples: samples,
	})
	if err != nil {
		result.Message = fmt.Sprintf("nonce 采集失败（扇区 %d）：%v", seed.Block/4, err)
		return result, err
	}
	result.Probes = append(result.Probes, probed)
	if len(probed.Samples) < 2 {
		result.Message = fmt.Sprintf("扇区 %d 只采到 %d 个 nonce，无法组成两对样本", seed.Block/4, len(probed.Samples))
		return result, errors.New("two distinct nonce samples are required")
	}
	seen := make(map[uint32]struct{}, len(probed.Samples))
	for _, sample := range probed.Samples {
		if _, exists := seen[sample.Nonce]; exists {
			continue
		}
		seen[sample.Nonce] = struct{}{}
		// The keystream belongs to the nonce Crypto1 was fed, which is the nonce
		// the tag moved to, not the one it started from.
		result.Pairs = append(result.Pairs, attack.StaticNestedPair{
			Nonce:     sample.Next,
			Keystream: sample.Keystream,
		})
		if len(result.Pairs) == 2 {
			break
		}
	}
	if len(result.Pairs) != 2 {
		result.Message = "采样不足以组成两对 (nonce, keystream)"
		return result, errors.New("two distinct nonce samples are required")
	}

	note(fmt.Sprintf("solving with nt=%08x/ks=%08x and nt=%08x/ks=%08x",
		result.Pairs[0].Nonce, result.Pairs[0].Keystream,
		result.Pairs[1].Nonce, result.Pairs[1].Keystream))

	// A card whose nested reply never changes has a static encrypted nonce: the
	// two-pair dual solver degenerates there, but the backdoored-nested solver is
	// built exactly for this trace.
	if s.backdoor != nil && isStaticNestedReply(result.Pairs) {
		note("nested 回复恒定，改用 backdoored-nested 求解（单次采样）")
		return s.backdoor.Solve(ctx, request, result, emit)
	}

	solved, err := s.solve.Recover(ctx, StaticNestedRequest{
		Card:    request.Card,
		Pairs:   result.Pairs,
		Sector:  request.Sector,
		KeyType: request.KeyType,
	}, emit)
	result.Candidates = solved.Candidates
	result.Verified = solved.Verified
	if err != nil {
		result.Message = "静态嵌套求解失败：" + err.Error()
		return result, err
	}
	if len(solved.Verified) == 0 {
		result.Message = fmt.Sprintf("求解器给出 %d 个候选，但没有一个能通过真卡认证", len(solved.Candidates))
		return result, nil
	}
	if len(result.Pairs) == 2 && result.Pairs[0].Nonce == result.Pairs[1].Nonce {
		result.Message = fmt.Sprintf("静态 nonce 卡：nt=%08x 恒定，已恢复并验证 %d 把密钥", result.Pairs[0].Nonce, len(solved.Verified))
	} else {
		result.Message = fmt.Sprintf("已恢复并验证 %d 把密钥", len(solved.Verified))
	}
	return result, nil
}

func keyTypeName(keyType nfc.KeyType) string {
	if keyType == nfc.KeyTypeB {
		return "B"
	}
	return "A"
}

func describeKey(key nfc.Key) string {
	const hexDigits = "0123456789ABCDEF"
	out := make([]byte, 12)
	for index, value := range key {
		out[index*2] = hexDigits[value>>4]
		out[index*2+1] = hexDigits[value&0x0f]
	}
	return string(out)
}

// isStaticNestedReply reports whether both pairs describe the same tag reply.
func isStaticNestedReply(pairs []attack.StaticNestedPair) bool {
	if len(pairs) < 2 {
		return false
	}
	return pairs[0].Nonce == pairs[1].Nonce && pairs[0].Keystream == pairs[1].Keystream
}
