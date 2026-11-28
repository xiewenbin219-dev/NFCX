package workflow

import (
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// NonceDistanceTracker watches mfoc's nested pre-flight output
//
//	Sector: 0, type A, probe 0, distance 65439 .....
//
// and decides whether the nested attack can work at all. mfoc measures how many
// PRNG steps separate two consecutive tag nonces, takes the median over all
// probes, and then only searches the window
//
//	[median - tolerance, median + tolerance]     (mfoc.c: NtProbe = prng_successor(Nt, median - tolerance))
//
// A card whose nonces advance tens of thousands of steps between authentications
// makes that window meaningless: every predicted nonce misses, so nested grinds
// through all probes and fails. Raising -T does not help, it only widens a wrong
// guess. Such cards belong to Hardnested (needs one (nt, ks) pair, no distance
// model) or to the static-nonce solver.
type NonceDistanceTracker struct {
	limit   uint32
	needed  int
	above   int
	samples []uint32
	median  uint32
	tripped bool
}

// DefaultNonceDistanceLimit is the median distance above which nested is written
// off. Healthy NXP cards measure in the tens to low hundreds; clones that break
// nested report five-digit distances.
const DefaultNonceDistanceLimit = 4096

// DefaultNonceDistanceSamples is how many probe lines must exceed the limit
// before the run is abandoned, so one corrupted frame does not kill the attack.
const DefaultNonceDistanceSamples = 2

var nonceDistanceRE = regexp.MustCompile(`distance\s+(\d+)`)

// NewNonceDistanceTracker builds a tracker. A zero limit or sample count falls
// back to the defaults, and NFCX_NONCE_DISTANCE_LIMIT overrides the limit.
func NewNonceDistanceTracker(limit uint32, samples int) *NonceDistanceTracker {
	if limit == 0 {
		limit = DefaultNonceDistanceLimit
		if raw := strings.TrimSpace(os.Getenv("NFCX_NONCE_DISTANCE_LIMIT")); raw != "" {
			if parsed, err := strconv.ParseUint(raw, 10, 32); err == nil && parsed > 0 {
				limit = uint32(parsed)
			}
		}
	}
	if samples <= 0 {
		samples = DefaultNonceDistanceSamples
	}
	return &NonceDistanceTracker{limit: limit, needed: samples}
}

// Observe feeds one chunk of mfoc output and reports whether nested should be
// abandoned. It is safe to call with partial lines: any complete "distance N"
// token in the chunk counts.
func (t *NonceDistanceTracker) Observe(chunk string) bool {
	if t == nil || t.tripped {
		return t != nil && t.tripped
	}
	matches := nonceDistanceRE.FindAllStringSubmatch(chunk, -1)
	for _, match := range matches {
		value, err := strconv.ParseUint(match[1], 10, 32)
		if err != nil {
			continue
		}
		t.samples = append(t.samples, uint32(value))
		if len(t.samples) > 9 {
			t.samples = t.samples[len(t.samples)-9:]
		}
		t.median = medianOf(t.samples)
		if uint64(value) > uint64(t.limit) {
			t.above++
			if t.above >= t.needed {
				t.tripped = true
				return true
			}
		} else {
			t.above = 0
		}
	}
	return t.tripped
}

// Tripped reports the current verdict.
func (t *NonceDistanceTracker) Tripped() bool { return t != nil && t.tripped }

// Median reports the last computed median distance.
func (t *NonceDistanceTracker) Median() uint32 {
	if t == nil {
		return 0
	}
	return t.median
}

// Limit reports the configured threshold.
func (t *NonceDistanceTracker) Limit() uint32 {
	if t == nil {
		return 0
	}
	return t.limit
}

// Reason renders a user-facing explanation for the switch to Hardnested.
func (t *NonceDistanceTracker) Reason() string {
	if t == nil || !t.tripped {
		return ""
	}
	return "卡片 nonce 距离中位数 " + strconv.FormatUint(uint64(t.median), 10) +
		" 远超嵌套搜索窗口（上限 " + strconv.FormatUint(uint64(t.limit), 10) +
		"），Nested 不可行，改用 Hardnested"
}

func medianOf(values []uint32) uint32 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]uint32(nil), values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}
