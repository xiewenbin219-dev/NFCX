package attack

import (
	"context"
	"encoding/binary"
	"fmt"
	"sync"

	"github.com/BennyThink/NFCX/internal/nfc"
)

// NonceProbe reproduces the nonce-collection dialogue recorded in mfoc's
// mf_enhanced_auth and reused by PCR532's mf_enhanced_auth_static:
//
//  1. send a plain authentication command and read the cleartext tag nonce Nt;
//  2. load the known key into Crypto1 and mix uid^Nt;
//  3. send {Nr} and the reader answer suc2(Nt) encrypted, with parity we
//     compute ourselves, as a raw bit frame;
//  4. check that the tag's answer is suc3(Nt).
//
// Every round reports the distance between Nt and suc3(Nt). A card that keeps
// returning the same nonce is a static-nonce (third generation) card, and nested
// cannot work on it no matter how many probes are run — which is exactly the
// verdict PCR532 prints before telling the user to fall back to a dictionary.
//
// The dialogue needs raw framing and caller-supplied parity, so it works through
// nfc.RawTransceiver rather than the ordinary Reader.
type NonceProbe struct {
	raw   nfc.RawTransceiver
	cards CardInfoSource
}

// CardInfoSource supplies the card UID; the ordinary Reader satisfies it.
type CardInfoSource interface {
	CardInfo(ctx context.Context) (nfc.CardInfo, error)
}

// NewNonceProbe binds the probe to a raw transceiver and a card-info source.
func NewNonceProbe(raw nfc.RawTransceiver, cards CardInfoSource) *NonceProbe {
	return &NonceProbe{raw: raw, cards: cards}
}

// NonceProbeConfig describes what to probe.
type NonceProbeConfig struct {
	// Key is a key the probe already holds for the exploit sector.
	Key nfc.Key
	// KeyType is A or B for that sector.
	KeyType nfc.KeyType
	// ExploitBlock is any block of the sector whose key is known.
	ExploitBlock byte
	// Samples is how many rounds to run; mfoc's default is 10.
	Samples int
	// ReaderNonce seeds the encrypted reader challenge. Any value is fine: the
	// tag only verifies the reader answer, never the reader nonce itself.
	ReaderNonce [4]byte
}

// NonceSample is one collected round.
type NonceSample struct {
	Nonce uint32
	Next  uint32
	// Keystream is what Crypto1 produced for uid^Next in that round. The static
	// nested solver consumes exactly this value alongside the nonce.
	Keystream uint32
	// EncryptedNonce and EncryptedParity are the raw bytes and parity bits the tag
	// sent for the re-issued authentication. The backdoored-nested attack needs
	// them as they arrived on the wire.
	EncryptedNonce  uint32
	EncryptedParity [4]byte
	Distance        int
}

// NonceProbeResult is the probe's verdict.
type NonceProbeResult struct {
	UID      uint32
	Samples  []NonceSample
	Attempts int
	Median   int
	Static   bool
	Verdict  string
}

// StaticNonceThreshold is the distance below which a PRNG is considered stalled.
const StaticNonceThreshold = 8

// NestedWindow is the half-range mfoc searches around a nonce (its -T default of
// 20, i.e. 40 in both directions). A distance beyond it cannot be brute-forced.
const NestedWindow = 40

// Run collects nonce distances from the selected card.
func (p *NonceProbe) Run(ctx context.Context, config NonceProbeConfig) (NonceProbeResult, error) {
	if p == nil || p.raw == nil {
		return NonceProbeResult{}, fmt.Errorf("nonce probe: a raw transceiver is required")
	}
	if config.Samples <= 0 {
		config.Samples = 10
	}
	uid, err := p.uid(ctx)
	if err != nil {
		return NonceProbeResult{}, err
	}
	sector, err := sectorOfBlock(config.ExploitBlock)
	if err != nil {
		return NonceProbeResult{}, err
	}

	// One selection drives the whole session, exactly like mfoc: re-selecting
	// between rounds would reset the very PRNG position the distance measures.
	result := NonceProbeResult{UID: uid}
	samples, lastErr := p.session(ctx, config, uid, sector)
	result.Samples = samples
	result.Attempts = len(samples)
	if len(samples) > 0 {
		result.Median = medianDistance(samples)
		result.Static = isStaticRun(samples)
	}
	result.Verdict = verdictFor(result, lastErr)
	if len(samples) == 0 && lastErr != nil {
		return NonceProbeResult{}, lastErr
	}
	return result, nil
}

func (p *NonceProbe) uid(ctx context.Context) (uint32, error) {
	if p.cards == nil {
		return 0, fmt.Errorf("nonce probe: a card info source is required")
	}
	card, err := p.cards.CardInfo(ctx)
	if err != nil {
		return 0, err
	}
	if len(card.UID) < 4 {
		return 0, fmt.Errorf("nonce probe: card UID has %d bytes, need at least 4", len(card.UID))
	}
	return binary.BigEndian.Uint32(card.UID[len(card.UID)-4:]), nil
}

// session runs the mfoc dialogue: one plain authentication, then a loop that
// re-issues the encrypted authentication command to harvest a fresh nonce each
// time. Each iteration measures how far the tag's PRNG moved between two
// consecutive authentications, which is the number that decides nested.
func (p *NonceProbe) session(ctx context.Context, config NonceProbeConfig, uid uint32, sector byte) ([]NonceSample, error) {
	command, ok := authCommandFor(config.KeyType)
	if !ok {
		return nil, fmt.Errorf("nonce probe: unknown key type %v", config.KeyType)
	}
	auth := buildAuthFrame(command, trailerBlock(sector))

	// Step 1: plain authentication, our own CRC, framing off.
	answer, err := p.raw.TransceiveRaw(ctx, auth)
	if err != nil {
		return nil, err
	}
	if len(answer) < 4 {
		return nil, fmt.Errorf("nonce probe: tag answered %d bytes to a plain auth, expected at least 4", len(answer))
	}
	nonce := binary.BigEndian.Uint32(answer[:4])

	// Step 2: complete the authentication so the card is in a known state.
	cipher := NewCrypto1(keyToUint64(config.Key))
	cipher.Word(nonce^uid, false)
	if err := p.completeAuthentication(ctx, cipher, config, nonce); err != nil {
		return nil, err
	}

	var samples []NonceSample
	var lastErr error
	for attempt := 0; attempt < config.Samples; attempt++ {
		// Step 3: re-issue the authentication command inside the session. The
		// tag answers with a new nonce encrypted under a fresh cipher state.
		encrypted := make([]byte, 4)
		parity := make([]byte, 4)
		for index := 0; index < 4; index++ {
			encrypted[index] = cipher.Byte(0x00, false) ^ auth[index]
			parity[index] = cipher.Filter() ^ OddParity8(auth[index])
		}
		response, err := p.raw.TransceiveBits(ctx, nfc.BitFrame{Data: encrypted, Parity: parity})
		if err != nil {
			lastErr = err
			break
		}
		if len(response.Data) < 4 {
			lastErr = fmt.Errorf("nonce probe: tag answered %d bits to the re-issued auth, expected 32", len(response.Data)*8)
			break
		}

		// Step 4: decrypt that nonce with a fresh cipher loaded from the known key.
		encryptedNonce := binary.BigEndian.Uint32(response.Data[:4])
		fresh := NewCrypto1(keyToUint64(config.Key))
		keystream := fresh.Word(encryptedNonce^uid, true)
		next := encryptedNonce ^ keystream

		var observedParity [4]byte
		for index := 0; index < 4; index++ {
			if index < len(response.Parity) {
				observedParity[index] = response.Parity[index] & 1
			}
		}
		samples = append(samples, NonceSample{
			Nonce:           nonce,
			Next:            next,
			Keystream:       keystream,
			EncryptedNonce:  encryptedNonce,
			EncryptedParity: observedParity,
			Distance:        NonceDistance(nonce, next),
		})

		// Step 5: close the new session so the next round starts clean.
		cipher = fresh
		if err := p.completeAuthentication(ctx, cipher, config, next); err != nil {
			lastErr = err
			break
		}
		nonce = next
	}
	return samples, lastErr
}

// completeAuthentication sends {Nr} plus the reader answer suc2(nt) encrypted and
// checks that the tag replies with suc3(nt). A mismatch means the cipher state or
// the parity ordering is wrong, and any sample after it would be garbage.
func (p *NonceProbe) completeAuthentication(ctx context.Context, cipher *Crypto1, config NonceProbeConfig, nt uint32) error {
	next := PRNGSuccessor(nt, 32)
	frame := make([]byte, 8)
	parity := make([]byte, 8)
	for index := 0; index < 4; index++ {
		plain := config.ReaderNonce[index]
		frame[index] = cipher.Byte(plain, false) ^ plain
		parity[index] = cipher.Filter() ^ OddParity8(plain)
	}
	for index := 4; index < 8; index++ {
		next = PRNGSuccessor(next, 8)
		plain := byte(next & 0xff)
		frame[index] = cipher.Byte(0x00, false) ^ plain
		parity[index] = cipher.Filter() ^ OddParity8(plain)
	}
	response, err := p.raw.TransceiveBits(ctx, nfc.BitFrame{Data: frame, Parity: parity})
	if err != nil {
		return err
	}
	if len(response.Data) < 4 {
		return fmt.Errorf("nonce probe: tag answered %d bits to the challenge, expected 32", len(response.Data)*8)
	}
	expected := PRNGSuccessor(next, 32)
	decrypted := cipher.Word(0x00000000, false) ^ binary.BigEndian.Uint32(response.Data[:4])
	if decrypted != expected {
		return fmt.Errorf("nonce probe: tag answer %08x does not match suc3(nt) %08x", decrypted, expected)
	}
	return nil
}

// NonceDistance mirrors the reference implementation exactly: it is not a step
// counter but a modular difference over the 16-bit sequence the PRNG walks, which
// is why mfoc reports values near 65535 for cards that jump far. PCR532 ships the
// same function in libpn53x_prng_check.so, so the numbers are directly comparable.
func NonceDistance(from uint32, to uint32) int {
	table := nonceDistanceTable()
	first := int(table[(from>>16)&0xffff])
	second := int(table[(to>>16)&0xffff])
	// The reference wraps modulo 65535, not 65536; using 65536 silently shifts
	// every distance by one and makes the numbers incomparable with mfoc.
	return (65535 + second - first) % 65535
}

var (
	nonceTableOnce sync.Once
	nonceTable     [65536]uint16
)

func nonceDistanceTable() *[65536]uint16 {
	nonceTableOnce.Do(func() {
		state := uint16(1)
		step := uint16(1)
		for {
			index := uint16(state>>8) | uint16(state&0xff)<<8
			nonceTable[index] = step
			step++
			if step == 0 {
				break
			}
			low := state
			feedback := (low ^ low>>2 ^ low>>3 ^ low>>5) & 1
			state = (state>>1)&0x7fff | feedback<<15
		}
	})
	return &nonceTable
}

func worstDistance(samples []NonceSample) int {
	worst := 0
	for _, sample := range samples {
		if sample.Distance > worst {
			worst = sample.Distance
		}
	}
	return worst
}

func medianDistance(samples []NonceSample) int {
	values := make([]int, len(samples))
	for index, sample := range samples {
		values[index] = sample.Distance
	}
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
	return values[len(values)/2]
}

func isStaticRun(samples []NonceSample) bool {
	// One sample proves nothing: a static card is only recognisable by repeating
	// the same nonce across authentications.
	if len(samples) < 2 {
		return false
	}
	first := samples[0].Nonce
	for _, sample := range samples {
		if sample.Nonce != first {
			return false
		}
	}
	return true
}

func verdictFor(result NonceProbeResult, lastErr error) string {
	failure := ""
	if lastErr != nil {
		failure = "；最后一轮失败：" + lastErr.Error()
	}
	if result.Attempts == 0 {
		return "未采集到任何 nonce" + failure
	}
	if result.Static {
		return fmt.Sprintf("nonce 恒定（%d 次全为 %08x），静态 nonce 卡，Nested 不可行%s", result.Attempts, result.Samples[0].Nonce, failure)
	}
	if worst := worstDistance(result.Samples); worst > NestedWindow {
		return fmt.Sprintf("nonce 距离最大 %d，远超嵌套搜索窗口 ±%d，Nested 不可行（与 mfoc 报 distance 过大一致）%s",
			worst, NestedWindow, failure)
	}
	if result.Median <= StaticNonceThreshold {
		return fmt.Sprintf("nonce 距离中位数 %d，PRNG 推进过小，Nested 基本无效%s", result.Median, failure)
	}
	return fmt.Sprintf("nonce 距离中位数 %d，PRNG 正常推进，可以走 Nested%s", result.Median, failure)
}

func authCommandFor(keyType nfc.KeyType) (byte, bool) {
	switch keyType {
	case nfc.KeyTypeA:
		return 0x60, true
	case nfc.KeyTypeB:
		return 0x61, true
	default:
		return 0, false
	}
}

// sectorOfBlock converts a block address to its sector for MIFARE Classic 1K/4K.
func sectorOfBlock(block byte) (byte, error) {
	value := int(block)
	switch {
	case value < 128:
		return byte(value / 4), nil
	case value < 256:
		return byte(32 + (value-128)/16), nil
	default:
		return 0, fmt.Errorf("nonce probe: block %d is outside a 4K card", block)
	}
}

// trailerBlock returns the trailer block of a MIFARE Classic sector.
func trailerBlock(sector byte) byte {
	value := int(sector)
	if value < 32 {
		return byte(value*4 + 3)
	}
	return byte(128 + (value-32)*16 + 15)
}

// buildAuthFrame returns {command, block, crc16} as ISO14443-A lays it out.
func buildAuthFrame(command byte, block byte) []byte {
	frame := []byte{command, block}
	crc := ISO14443ACRC(frame)
	return append(frame, byte(crc&0xff), byte(crc>>8))
}

func keyToUint64(key nfc.Key) uint64 {
	var value uint64
	for index := 0; index < 6; index++ {
		value = value<<8 | uint64(key[index])
	}
	return value
}

// ISO14443ACRC is the CRC_A used on the wire: reflected polynomial 0x8408, seed
// 0x6363, transmitted little endian.
func ISO14443ACRC(data []byte) uint16 {
	crc := uint16(0x6363)
	for _, value := range data {
		crc ^= uint16(value)
		for bit := 0; bit < 8; bit++ {
			if crc&0x0001 != 0 {
				crc = crc>>1 ^ 0x8408
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

// BuildAuthFrameForDebug exposes the frame builder to the diagnostic tool.
func BuildAuthFrameForDebug(command byte, sector byte) []byte { return buildAuthFrame(command, sector) }
