package attack

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BennyThink/NFCX/internal/nfc"
	runtimebundle "github.com/BennyThink/NFCX/internal/runtime"
)

func TestMFoCEngineAvailabilityAndSuccessfulValidatedDump(t *testing.T) {
	card := nfc.CardInfo{UID: []byte{1, 2, 3, 4}, ATQA: [2]byte{4, 0}, SAK: 0x08}
	key := nfc.Key{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	engine := NewMFoCEngine(runtimebundle.NewLocator(fixtureRuntimeRoot), MFoCInvocation{
		Card: card, KnownKeys: []MFoCKnownKey{{Sector: 3, Type: nfc.KeyTypeB, Value: key}},
	})
	if err := engine.Available(context.Background()); err != nil {
		t.Fatalf("available: %v", err)
	}
	var visible strings.Builder
	result, err := engine.Run(context.Background(), AttackRequest{
		Device: nfc.DeviceInfo{ConnString: "pn532_uart:/dev/reader with spaces"}, WorkingDir: t.TempDir(),
	}, func(event AttackEvent) { visible.WriteString(event.Data) })
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !result.Validated || result.ExitCode != 0 || result.Version != MFoCVersion || len(result.Artifacts) != 1 || len(result.Artifacts[0].Data) != 1024 {
		t.Fatalf("result = %+v", result)
	}
	if !strings.Contains(strings.ToLower(visible.String()), "ffffffffffff") {
		t.Fatalf("visible log did not retain the MFOC key output: %q", visible.String())
	}
}

func TestMFoCEngineFailureModes(t *testing.T) {
	card := nfc.CardInfo{UID: []byte{1, 2, 3, 4}, SAK: 0x08}
	key := nfc.Key{1, 2, 3, 4, 5, 6}
	for _, test := range []struct {
		name string
		mode string
		want error
	}{{"nonzero", "nonzero", ErrExit}, {"missing", "missing", ErrValidation}, {"corrupt", "corrupt", ErrValidation}, {"dirty-padding", "dirty-padding", ErrValidation}} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewMFoCEngine(runtimebundle.NewLocator(fixtureRuntimeRoot), MFoCInvocation{Card: card, KnownKeys: []MFoCKnownKey{{Sector: 0, Type: nfc.KeyTypeA, Value: key}}})
			engine.extraEnv = map[string]string{"NFCX_FAKE_MFOC_MODE": test.mode}
			_, err := engine.Run(context.Background(), AttackRequest{Device: nfc.DeviceInfo{ConnString: "pn532_uart:/dev/test"}, WorkingDir: t.TempDir()}, nil)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v; want %v", err, test.want)
			}
		})
	}
}

func TestMFoCEngineTimeout(t *testing.T) {
	card := nfc.CardInfo{UID: []byte{1, 2, 3, 4}, SAK: 0x08}
	engine := NewMFoCEngine(runtimebundle.NewLocator(fixtureRuntimeRoot), MFoCInvocation{Card: card, KnownKeys: []MFoCKnownKey{{Sector: 0, Type: nfc.KeyTypeA, Value: nfc.Key{1}}}})
	engine.extraEnv = map[string]string{"NFCX_FAKE_MFOC_MODE": "hang"}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := engine.Run(ctx, AttackRequest{Device: nfc.DeviceInfo{ConnString: "pn532_uart:/dev/test"}, WorkingDir: t.TempDir()}, nil)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("error = %v", err)
	}
}

func TestMFoCArgumentsDeduplicateTypedSeeds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "result with spaces.mfd")
	first := nfc.Key{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	second := nfc.Key{1, 2, 3, 4, 5, 6}
	arguments := mfocArguments([]MFoCKnownKey{
		{Sector: 1, Type: nfc.KeyTypeA, Value: first},
		{Sector: 9, Type: nfc.KeyTypeB, Value: first},
		{Sector: 2, Type: nfc.KeyTypeB, Value: second},
	}, path)
	want := []string{"-k", "010203040506", "-k", "AABBCCDDEEFF", "-O", path}
	if strings.Join(arguments, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("arguments = %#v; want %#v", arguments, want)
	}
}

func TestMFoCProgressParserAcceptsArbitraryChunks(t *testing.T) {
	var events []AttackEvent
	stream := newMFoCStreamEmitter(func(event AttackEvent) { events = append(events, event) }, 16, "mfoc")
	for _, chunk := range []string{"Sec", "tor: 7, type A", ", probe 0\n[Key: aabb", "ccddeeff]\n"} {
		stream.emit(AttackEvent{Engine: "mfoc", State: StateRunning, Stream: StreamStdout, Data: chunk})
	}
	stream.flush()
	combined := ""
	progress := false
	for _, event := range events {
		combined += event.Data
		progress = progress || strings.Contains(event.Message, "sector 7")
	}
	if !progress || !strings.Contains(strings.ToLower(combined), "aabbccddeeff") {
		t.Fatalf("events = %+v", events)
	}
}

// The nested pre-flight must stay short: upstream's 20 probes cost minutes on a
// real reader before the attack even starts.
func TestMFoCArgumentsKeepTheProbeCountShort(t *testing.T) {
	t.Setenv("NFCX_MFOC_PROBES", "")
	args := mfocNestedArguments([]MFoCKnownKey{{Value: nfc.Key{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}}}, "/tmp/out.mfd")
	joined := strings.Join(args, " ")
	// Without an explicit override mfoc keeps its own 20-probe default: cutting
	// it short makes hard cards fail with "increase the probes".
	if strings.Contains(joined, "-P ") {
		t.Fatalf("arguments must not override the probe count by default: %v", args)
	}
	if !strings.Contains(joined, "-O /tmp/out.mfd") {
		t.Fatalf("arguments lack the output path: %v", args)
	}
	t.Setenv("NFCX_MFOC_PROBES", "5")
	if got := strings.Join(mfocNestedArguments(nil, "/tmp/x.mfd"), " "); !strings.Contains(got, "-P 5") {
		t.Fatalf("NFCX_MFOC_PROBES was ignored: %s", got)
	}
}

// Darkside must use the stock mfcuk command line and short delays.
func TestMFCUKArgumentsAreAcceptedByStockMfcuk(t *testing.T) {
	args := strings.Join(mfcukArguments(), " ")
	if strings.Contains(args, "0:A") {
		t.Fatalf("mfcukArguments() uses the PCR532-only sector suffix: %s", args)
	}
	if !strings.Contains(args, "-R 0") || !strings.Contains(args, "-s 10 -S 10") {
		t.Fatalf("mfcukArguments() = %s, want short delays and -R 0", args)
	}
}
