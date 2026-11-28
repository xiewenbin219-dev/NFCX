package workflow_test

import (
	"testing"

	"github.com/BennyThink/NFCX/internal/workflow"
)

// The exact line mfoc printed on the card whose nonces jumped 65439 steps.
const badDistanceLine = "Sector: 0, type A, probe 0, distance 65439 ....."

func TestNonceDistanceTrackerTripsOnRunawayDistances(t *testing.T) {
	tracker := workflow.NewNonceDistanceTracker(0, 2)
	if tracker.Observe(badDistanceLine) {
		t.Fatal("one probe must not abandon nested yet")
	}
	if !tracker.Observe("Sector: 0, type A, probe 1, distance 65439 .....") {
		t.Fatal("two runaway probes must trip the watchdog")
	}
	if tracker.Median() != 65439 {
		t.Fatalf("median = %d, want 65439", tracker.Median())
	}
	reason := tracker.Reason()
	if reason == "" {
		t.Fatal("a tripped tracker must explain itself")
	}
	t.Logf("%s", reason)
}

func TestNonceDistanceTrackerIgnoresHealthyCards(t *testing.T) {
	tracker := workflow.NewNonceDistanceTracker(0, 2)
	for _, line := range []string{
		"Sector: 0, type A, probe 0, distance 96 .....",
		"Sector: 0, type A, probe 1, distance 128 .....",
		"Sector: 0, type A, probe 2, distance 110 .....",
	} {
		if tracker.Observe(line) {
			t.Fatalf("healthy distance tripped the watchdog: %s", line)
		}
	}
	if tracker.Tripped() {
		t.Fatal("tracker must stay calm for a normal card")
	}
}

// A single corrupted frame must not abandon the nested run.
func TestNonceDistanceTrackerNeedsConsecutiveOutliers(t *testing.T) {
	tracker := workflow.NewNonceDistanceTracker(0, 2)
	if tracker.Observe("Sector: 0, type A, probe 0, distance 70000 .....") {
		t.Fatal("tripped on the first outlier")
	}
	if tracker.Observe("Sector: 0, type A, probe 1, distance 120 .....") {
		t.Fatal("a normal probe must reset the outlier counter")
	}
	if tracker.Observe("Sector: 0, type A, probe 2, distance 70000 .....") {
		t.Fatal("non-consecutive outliers must not trip")
	}
}

// Chunks from the process stream may contain several probes at once.
func TestNonceDistanceTrackerParsesBatchedChunks(t *testing.T) {
	tracker := workflow.NewNonceDistanceTracker(0, 2)
	chunk := "Sector: 0, type A, probe 3, distance 65439 .....\nSector: 0, type A, probe 4, distance 65439 .....\n"
	if !tracker.Observe(chunk) {
		t.Fatal("batched probes must be detected")
	}
}
