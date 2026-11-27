package attack

import (
	"bytes"
	"errors"
	"strings"
)

// ErrStaticNonce reports a card whose nonce behaviour the pinned libnfc-family
// engines cannot work with: static (repeating) nonces, static encrypted nonces
// (FM11RF08S-class), or a PRNG that is not predictable. Every mfoc/mfcuk
// generation fails here, and hardnested additionally cannot collect the
// thousands of distinct nonces it needs.
//
// Detecting it from the engine output turns a multi-hour stall into an
// immediate, explainable failure.
var ErrStaticNonce = errors.New("card nonce behaviour is incompatible with the pinned attack engines")

// staticNonceMarkers are the diagnostics printed by the bundled engines when
// nonce collection is impossible. They are deliberately specific: mfoc's
// "Card is not vulnerable to nested attack" is NOT included, because
// mfoc-hardnested legitimately emits it and then falls through to hardnested.
var staticNonceMarkers = []string{
	"static encrypted nonce",
	"static nonce detected",
	"nonce is static",
	"static_nonce",
	"prng is not predictable",
	"nonces are not random",
	"cannot collect nonces",
	"failed to collect nonces",
}

// detectStaticNonce returns the matched engine line, or "" when nothing in the
// output indicates a nonce incompatibility.
func detectStaticNonce(streams ...[]byte) string {
	for _, stream := range streams {
		if len(stream) == 0 {
			continue
		}
		lowered := bytes.ToLower(stream)
		for _, marker := range staticNonceMarkers {
			if index := bytes.Index(lowered, []byte(marker)); index >= 0 {
				return firstLine(stream, index)
			}
		}
	}
	return ""
}

// firstLine returns the human-readable line containing offset.
func firstLine(stream []byte, offset int) string {
	start := bytes.LastIndexByte(stream[:offset], '\n') + 1
	end := bytes.IndexByte(stream[offset:], '\n')
	if end < 0 {
		end = len(stream)
	} else {
		end += offset
	}
	if start < 0 || end > len(stream) || start >= end {
		return ""
	}
	return strings.TrimSpace(string(stream[start:end]))
}
