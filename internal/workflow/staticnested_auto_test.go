package workflow

import (
	"context"
	"encoding/binary"
	"testing"

	"github.com/BennyThink/NFCX/internal/attack"
	"github.com/BennyThink/NFCX/internal/nfc"
)

// staticCard answers every authentication with the same nonce, which is the
// property the whole static-nested attack exists for.
type staticCard struct {
	uid       uint32
	nonce     uint32
	advance   bool
	keystream uint32
	calls     int
}

func (c *staticCard) CardInfo(context.Context) (nfc.CardInfo, error) {
	return nfc.CardInfo{UID: []byte{0x60, 0x8a, 0xc3, 0xa1}}, nil
}

func (c *staticCard) TransceiveRaw(context.Context, []byte) ([]byte, error) {
	c.calls++
	value := c.nonce
	if c.advance {
		value += uint32(c.calls)
	}
	out := make([]byte, 4)
	binary.BigEndian.PutUint32(out, value)
	return out, nil
}

func (c *staticCard) TransceiveBits(_ context.Context, frame nfc.BitFrame) (nfc.BitFrame, error) {
	if len(frame.Data) == 4 {
		out := nfc.BitFrame{Data: make([]byte, 4), Parity: make([]byte, 4)}
		binary.BigEndian.PutUint32(out.Data, c.nonce^c.keystream)
		return out, nil
	}
	return nfc.BitFrame{Data: make([]byte, 4), Parity: make([]byte, 4)}, nil
}

// collectorStub returns canned probe results in order.
type collectorStub struct {
	results []attack.NonceProbeResult
	err     error
}

func (c *collectorStub) Probe(context.Context, NonceProbeRequest) (attack.NonceProbeResult, error) {
	if c.err != nil {
		return attack.NonceProbeResult{}, c.err
	}
	if len(c.results) == 0 {
		return attack.NonceProbeResult{}, nil
	}
	result := c.results[0]
	c.results = c.results[1:]
	return result, nil
}

func TestStaticNestedAttackNeedsTwoDistinctNonces(t *testing.T) {
	collector := &collectorStub{results: []attack.NonceProbeResult{
		{Samples: []attack.NonceSample{{Nonce: 0x11111111, Next: 0x11111111, Keystream: 0x1}}},
	}}
	service := &StaticNestedAttackService{probe: collector, solve: &StaticNestedService{}}
	result, err := service.Run(context.Background(), StaticNestedAutoRequest{
		Card:   nfc.CardInfo{UID: []byte{0x60, 0x8a, 0xc3, 0xa1}},
		Seeds:  []SeedKey{{Key: nfc.Key{1}, KeyType: nfc.KeyTypeA, Block: 7}},
		Sector: 0, KeyType: nfc.KeyTypeA, Samples: 2,
	}, nil)
	if err == nil {
		t.Fatal("a single sample must not be handed to the solver")
	}
	if len(result.Pairs) != 0 {
		t.Fatalf("pairs = %v; want none", result.Pairs)
	}
}

func TestStaticNestedAttackUsesKeystreamsOfDistinctNonces(t *testing.T) {
	collector := &collectorStub{results: []attack.NonceProbeResult{
		{Samples: []attack.NonceSample{
			{Nonce: 0xaaaaaaa1, Next: 0xbbbbbbb1, Keystream: 0x1111},
			{Nonce: 0xaaaaaaa2, Next: 0xbbbbbbb2, Keystream: 0x2222},
		}},
	}}
	service := &StaticNestedAttackService{probe: collector, solve: &StaticNestedService{}}
	result, _ := service.Run(context.Background(), StaticNestedAutoRequest{
		Card:   nfc.CardInfo{UID: []byte{0x60, 0x8a, 0xc3, 0xa1}},
		Seeds:  []SeedKey{{Key: nfc.Key{1}, KeyType: nfc.KeyTypeA, Block: 7}},
		Sector: 0, KeyType: nfc.KeyTypeA, Samples: 2,
	}, nil)
	if len(result.Pairs) != 2 {
		t.Fatalf("pairs = %d; want 2", len(result.Pairs))
	}
	// The pair carries the nonce Crypto1 was fed, which is the advanced one.
	if result.Pairs[0].Nonce != 0xbbbbbbb1 || result.Pairs[1].Nonce != 0xbbbbbbb2 {
		t.Fatalf("pairs carry the wrong nonce: %+v", result.Pairs)
	}
	if result.Pairs[0].Keystream != 0x1111 || result.Pairs[1].Keystream != 0x2222 {
		t.Fatalf("keystreams do not match their samples: %+v", result.Pairs)
	}
}

// TestStaticNestedSolverRecoversAKnownKey proves the offline chain end to end:
// two (nonce, keystream) pairs captured for one key must come back as that key.
// This is the plumbing the hardware path has to feed, and it is checked against
// the real solver binary rather than a mock.
func TestStaticNestedSolverRecoversAKnownKey(t *testing.T) {
	if _, err := attack.StaticNestedPath(nil); err != nil {
		t.Skipf("solver not built: %v", err)
	}
	const uid = uint32(0x608ac3a1)
	key := [6]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	pairs := make([]attack.StaticNestedPair, 0, 2)
	for _, nonce := range []uint32{0x11223344, 0x55667788} {
		state := attack.NewCrypto1(bytesToKeyUint64(key))
		pairs = append(pairs, attack.StaticNestedPair{
			Nonce:     nonce,
			Keystream: state.Word(nonce^uid, false),
		})
	}

	engine := attack.NewStaticNestedEngine(nil, attack.StaticNestedInvocation{
		Card:  nfc.CardInfo{UID: []byte{0x60, 0x8a, 0xc3, 0xa1}},
		Pairs: pairs,
	})
	result, err := engine.Run(context.Background(), attack.AttackRequest{}, nil)
	if err != nil {
		t.Fatalf("engine.Run() error = %v", err)
	}
	found := false
	for _, candidate := range result.Keys {
		if hexKey(candidate) == hexKey(nfc.Key(key)) {
			found = true
		}
	}
	if !found {
		t.Fatalf("solver keys = %v; want %x", result.Keys, key)
	}
}

func bytesToKeyUint64(key [6]byte) uint64 {
	var value uint64
	for _, b := range key {
		value = value<<8 | uint64(b)
	}
	return value
}

func hexKey(key nfc.Key) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 12)
	for i, b := range key {
		out[i*2] = digits[b>>4]
		out[i*2+1] = digits[b&0x0f]
	}
	return string(out)
}

func TestStaticNestedReplyDetection(t *testing.T) {
	static := []attack.StaticNestedPair{{Nonce: 5, Keystream: 7}, {Nonce: 5, Keystream: 7}}
	if !isStaticNestedReply(static) {
		t.Fatal("identical replies must be recognised as static")
	}
	changing := []attack.StaticNestedPair{{Nonce: 5, Keystream: 7}, {Nonce: 6, Keystream: 7}}
	if isStaticNestedReply(changing) {
		t.Fatal("differing replies must not be treated as static")
	}
	if isStaticNestedReply([]attack.StaticNestedPair{{Nonce: 5}}) {
		t.Fatal("a single pair cannot prove a static reply")
	}
}
