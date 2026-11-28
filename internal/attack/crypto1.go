package attack

// Crypto1 is the MIFARE Classic stream cipher as implemented by Proxmark3's
// crapto1 (tools/staticnested/src/crypto1.c). NFCX needs its own copy because
// the static-nonce attacks keep the cipher state in software and drive the
// reader frame by frame; no library call can do that for us.
//
// Field for field this mirrors the C original, including the odd/even split of
// the 48-bit LFSR, so every step can be checked against the reference tool.
type Crypto1 struct {
	odd  uint32
	even uint32
}

// Filter constants from the reference implementation.
const (
	lfPolyOdd  = 0x29CE5C
	lfPolyEven = 0x870804
	filterPoly = uint32(0xEC57E80A)
)

// Bit returns bit n of x, matching the C macro BIT(x, n).
func bitAt(x uint32, n uint) uint32 { return x >> n & 1 }

// NewCrypto1 loads a 48-bit key into a fresh cipher state.
func NewCrypto1(key uint64) *Crypto1 {
	state := &Crypto1{}
	for i := 47; i > 0; i -= 2 {
		state.odd = state.odd<<1 | uint32(key>>uint((i-1)^7)&1)
		state.even = state.even<<1 | uint32(key>>uint(i^7)&1)
	}
	return state
}

// Filter is the non-linear output function of the LFSR.
func (c *Crypto1) Filter() uint8 {
	x := c.odd
	f := uint32(0xf22c0>>(x&0xf)) & 16
	f |= uint32(0x6c9c0>>(x>>4&0xf)) & 8
	f |= uint32(0x3c8b0>>(x>>8&0xf)) & 4
	f |= uint32(0x1e458>>(x>>12&0xf)) & 2
	f |= uint32(0x0d938>>(x>>16&0xf)) & 1
	return uint8(filterPoly >> f & 1)
}

// Bit clocks one bit through the cipher. When encrypted is true the keystream
// bit feeds back into the state, which is what makes encryption and decryption
// differ. The returned bit is the keystream bit produced by the old state.
func (c *Crypto1) Bit(in uint8, encrypted bool) uint8 {
	ret := c.Filter()

	feedin := uint32(0)
	if encrypted {
		feedin = uint32(ret)
	}
	if in&1 != 0 {
		feedin ^= 1
	}
	feedin ^= lfPolyOdd & c.odd
	feedin ^= lfPolyEven & c.even
	c.even = c.even<<1 | uint32(evenParity32(feedin))

	c.odd, c.even = c.even, c.odd
	return ret
}

// Byte clocks eight bits, least significant bit first.
func (c *Crypto1) Byte(in byte, encrypted bool) byte {
	var out byte
	for i := uint(0); i < 8; i++ {
		out |= c.Bit(byte(in>>i)&1, encrypted) << i
	}
	return out
}

// Word clocks 32 bits, least significant bit first, but assembles the result
// with the byte order the protocol expects (the C original shifts by 24^n).
func (c *Crypto1) Word(in uint32, encrypted bool) uint32 {
	var out uint32
	for n := uint(0); n < 32; n++ {
		bit := c.Bit(uint8(in>>(24^n)&1), encrypted)
		out |= uint32(bit) << (24 ^ n)
	}
	return out
}

// LFSR reconstructs the 48-bit shift register contents.
func (c *Crypto1) LFSR() uint64 {
	var value uint64
	for i := 23; i >= 0; i-- {
		value = value<<1 | uint64(bitAt(c.odd, uint(i)^3))
		value = value<<1 | uint64(bitAt(c.even, uint(i)^3))
	}
	return value
}

// Odd returns the odd half of the register, exposed for cross-checks.
func (c *Crypto1) Odd() uint32 { return c.odd }

// Even returns the even half of the register, exposed for cross-checks.
func (c *Crypto1) Even() uint32 { return c.even }

// PRNGSuccessor advances a MIFARE Classic tag nonce by n steps.
func PRNGSuccessor(x uint32, n uint32) uint32 {
	x = swapEndian32(x)
	for ; n > 0; n-- {
		x = x>>1 | (x>>16^x>>18^x>>19^x>>21)<<31
	}
	return swapEndian32(x)
}

func swapEndian32(x uint32) uint32 {
	x = (x>>8)&0xff00ff | (x&0xff00ff)<<8
	return x>>16 | x<<16
}

// EvenParity32 is exported because the protocol's parity bits are computed on
// the wire, not just inside the cipher.
func EvenParity32(x uint32) uint8 { return evenParity32(x) }

// OddParity8 returns the odd-parity bit for one byte, as sent on the wire.
func OddParity8(x byte) uint8 { return oddParity32(uint32(x)) }

func evenParity32(x uint32) uint8 {
	x ^= x >> 16
	x ^= x >> 8
	x ^= x >> 4
	x &= 0xf
	return uint8((uint32(0x6996) >> x) & 1)
}

func oddParity32(x uint32) uint8 { return evenParity32(x) ^ 1 }
