package attack

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/nfc"
	runtimebundle "github.com/BennyThink/NFCX/internal/runtime"
)

// mfkey32 and mfkey32v2 recover a MIFARE Classic key from reader-side
// authentication traces: the attacker only needs the 32-bit reader responses
// (ar) captured while a reader authenticated to a card. Both run fully offline
// and finish in milliseconds, which is why PCR532 exposes them as the instant
// path for cards that leak their reader exchanges.
//
//	mfkey32    uid nt nr0 ar0 nr1 ar1        (same tag nonce, two reader challenges)
//	mfkey32v2  uid nt0 nr0 ar0 nt1 nr1 ar1   (two different tag nonces, moebius)
var (
	mfkey32Executable = runtimebundle.Executable{
		ID: "mfkey32", FileName: "mfkey32", WindowsFileName: "mfkey32.exe",
	}
	mfkey32v2Executable = runtimebundle.Executable{
		ID: "mfkey32v2", FileName: "mfkey32v2", WindowsFileName: "mfkey32v2.exe",
	}
	mfkey64Executable = runtimebundle.Executable{
		ID: "mfkey64", FileName: "mfkey64", WindowsFileName: "mfkey64.exe",
	}
	mfkey32FoundRE = regexp.MustCompile(`Found Key:\s*\[\s*([0-9a-fA-F]{12})\s*\]`)
)

// ErrMfkey32Input reports malformed trace material.
var ErrMfkey32Input = errors.New("mfkey32 input is invalid")

// Mfkey32Variant selects the solver for the trace shape.
type Mfkey32Variant string

const (
	// Mfkey32Classic takes uid nt nr0 ar0 nr1 ar1.
	Mfkey32Classic Mfkey32Variant = "mfkey32"
	// Mfkey32Moebius takes uid nt0 nr0 ar0 nt1 nr1 ar1.
	Mfkey32Moebius Mfkey32Variant = "mfkey32v2"
	// Mfkey64 takes uid nt nr ar at: the complete encrypted authentication
	// exchange, which is what card emulation captures from a real reader.
	Mfkey64 Mfkey32Variant = "mfkey64"
)

// Mfkey32Trace is one reader-authentication capture.
type Mfkey32Trace struct {
	UID uint32
	NT0 uint32
	NR0 uint32
	AR0 uint32
	// Moebius traces carry a second tag nonce; classic traces reuse NT0.
	NT1 uint32
	NR1 uint32
	AR1 uint32
	// AT is the encrypted tag answer used by mfkey64 only.
	AT uint32

	Variant Mfkey32Variant
}

// Mfkey32Result carries the recovered key.
type Mfkey32Result struct {
	Key nfc.Key `json:"key"`
	// Sector and KeyType are only meaningful once the key has been verified
	// against a card.
	Sector  int         `json:"sector"`
	KeyType nfc.KeyType `json:"keyType"`
	Matched bool        `json:"matched"`
}

// Mfkey32Engine wraps the vendored Proxmark3 solvers.
type Mfkey32Engine struct {
	locator    *runtimebundle.Locator
	runner     *processRunner
	invocation Mfkey32Trace
}

// NewMfkey32Engine binds the engine to one trace.
func NewMfkey32Engine(locator *runtimebundle.Locator, trace Mfkey32Trace) *Mfkey32Engine {
	return &Mfkey32Engine{locator: locator, runner: newProcessRunner(), invocation: trace}
}

// Name reports the bundled executable id used in events and diagnostics.
func (e *Mfkey32Engine) Name() string { return string(e.variant()) }

func (e *Mfkey32Engine) variant() Mfkey32Variant {
	switch e.invocation.Variant {
	case Mfkey32Moebius:
		return Mfkey32Moebius
	case Mfkey64:
		return Mfkey64
	default:
		return Mfkey32Classic
	}
}

func (e *Mfkey32Engine) executable() runtimebundle.Executable {
	switch e.variant() {
	case Mfkey32Moebius:
		return mfkey32v2Executable
	case Mfkey64:
		return mfkey64Executable
	default:
		return mfkey32Executable
	}
}

// Mfkey32Path resolves a solver binary for diagnostics and tests. The
// NFCX_MFKEY32_BIN override wins; otherwise the bundled runtime is used and the
// in-tree build output is the development fallback.
func Mfkey32Path(locator *runtimebundle.Locator, variant Mfkey32Variant) (string, error) {
	name := "mfkey32"
	override := "NFCX_MFKEY32_BIN"
	switch variant {
	case Mfkey32Moebius:
		name = "mfkey32v2"
		override = "NFCX_MFKEY32V2_BIN"
	case Mfkey64:
		name = "mfkey64"
		override = "NFCX_MFKEY64_BIN"
	}
	if value := strings.TrimSpace(os.Getenv(override)); value != "" {
		if _, err := os.Stat(value); err != nil {
			return "", fmt.Errorf("%s: %w", override, err)
		}
		return value, nil
	}
	executable := mfkey32Executable
	switch variant {
	case Mfkey32Moebius:
		executable = mfkey32v2Executable
	case Mfkey64:
		executable = mfkey64Executable
	}
	if locator != nil {
		if path, err := locator.Resolve(executable); err == nil {
			return path, nil
		}
	}
	prefixes := []string{"", "..", filepath.Join("..", ".."), filepath.Join("..", "..", "..")}
	names := []string{name, name + ".exe"}
	for _, prefix := range prefixes {
		for _, fileName := range names {
			candidate := filepath.Join(prefix, "tools", "staticnested", "out", fileName)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				absolute, absErr := filepath.Abs(candidate)
				if absErr != nil {
					continue
				}
				return absolute, nil
			}
		}
	}
	return "", fmt.Errorf("%s solver is not available in the bundled runtime", name)
}

// Available reports whether the solver can be executed.
func (e *Mfkey32Engine) Available(context.Context) error {
	_, err := Mfkey32Path(e.locator, e.variant())
	return err
}

// Arguments renders the solver command line.
func (e *Mfkey32Engine) Arguments() ([]string, error) {
	trace := e.invocation
	if trace.UID == 0 && trace.NR0 == 0 && trace.AR0 == 0 {
		return nil, fmt.Errorf("%w: no trace material", ErrMfkey32Input)
	}
	classic := []string{
		fmt.Sprintf("%08x", trace.UID),
		fmt.Sprintf("%08x", trace.NT0),
		fmt.Sprintf("%08x", trace.NR0),
		fmt.Sprintf("%08x", trace.AR0),
		fmt.Sprintf("%08x", trace.NR1),
		fmt.Sprintf("%08x", trace.AR1),
	}
	if e.variant() == Mfkey32Moebius {
		return []string{
			classic[0], classic[1], classic[2], classic[3],
			fmt.Sprintf("%08x", trace.NT1), classic[4], classic[5],
		}, nil
	}
	if e.variant() == Mfkey64 {
		return []string{classic[0], classic[1], classic[2], classic[3], fmt.Sprintf("%08x", trace.AT)}, nil
	}
	return classic, nil
}

// Run executes the solver and parses the recovered key.
func (e *Mfkey32Engine) Run(ctx context.Context, request AttackRequest, emit func(AttackEvent)) (AttackResult, error) {
	result := AttackResult{Engine: e.Name(), ExitCode: -1}
	if ctx == nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), ExitCode: -1, Detail: "mfkey32 context is required"}
	}
	args, err := e.Arguments()
	if err != nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), ExitCode: -1, Detail: err.Error(), Cause: err}
	}
	path, err := Mfkey32Path(e.locator, e.variant())
	if err != nil {
		return result, &Error{Code: CodeUnavailable, Engine: e.Name(), ExitCode: -1, Detail: err.Error(), Cause: err}
	}
	if emit != nil {
		emit(AttackEvent{Engine: e.Name(), State: StateStarting, Message: "recovering key from reader traces"})
	}
	timeout := request.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	process, runErr := e.runner.run(runCtx, e.Name(), command{Path: path, Args: args}, nil)
	result.ExitCode = process.ExitCode
	result.StartedAt = process.StartedAt
	result.FinishedAt = process.EndedAt
	result.Stdout = process.Stdout
	result.Stderr = process.Stderr
	if runErr != nil {
		return result, enrichEngineError(runErr, result)
	}
	key, parseErr := ParseMfkey32Key(process.Stdout)
	if parseErr != nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), ExitCode: result.ExitCode, Detail: parseErr.Error(), Cause: parseErr}
	}
	result.Keys = []nfc.Key{key}
	result.Validated = true
	if emit != nil {
		emit(AttackEvent{Engine: e.Name(), State: StateValidatingResult, Message: fmt.Sprintf("recovered key %X", key)})
	}
	return result, nil
}

// ParseMfkey32Key extracts the recovered key from solver output.
func ParseMfkey32Key(stdout []byte) (nfc.Key, error) {
	match := mfkey32FoundRE.FindSubmatch(stdout)
	if match == nil {
		return nfc.Key{}, errors.New("solver did not recover a key")
	}
	decoded, err := hex.DecodeString(string(match[1]))
	if err != nil || len(decoded) != 6 {
		return nfc.Key{}, errors.New("solver key is malformed")
	}
	var key nfc.Key
	copy(key[:], decoded)
	return key, nil
}

// ParseMfkey32Input accepts either
//
//	uid nt nr0 ar0 nr1 ar1            (classic, six words)
//	uid nt0 nr0 ar0 nt1 nr1 ar1       (moebius, seven words)
//
// as one line, whitespace separated, with or without 0x prefixes; or the same
// fields as "key=value" pairs separated by whitespace, commas or newlines.
func ParseMfkey32Input(input string) (Mfkey32Trace, error) {
	fields := splitMfkeyFields(input)
	words := make([]uint32, 0, 7)
	for _, field := range fields {
		if name, value, found := strings.Cut(field, "="); found {
			value = strings.TrimSpace(value)
			if !recognisedMfkeyField(strings.ToLower(strings.TrimSpace(name))) {
				continue
			}
			_ = name
			field = value
		}
		if field == "" {
			continue
		}
		word, err := parseHexWord(field)
		if err != nil {
			return Mfkey32Trace{}, fmt.Errorf("%w: %q is not a 32-bit hex word", ErrMfkey32Input, field)
		}
		words = append(words, word)
	}
	switch len(words) {
	case 6:
		return Mfkey32Trace{
			UID: words[0], NT0: words[1], NR0: words[2], AR0: words[3],
			NT1: words[1], NR1: words[4], AR1: words[5],
			Variant: Mfkey32Classic,
		}, nil
	case 5:
		return Mfkey32Trace{
			UID: words[0], NT0: words[1], NR0: words[2], AR0: words[3], AT: words[4],
			Variant: Mfkey64,
		}, nil
	case 7:
		return Mfkey32Trace{
			UID: words[0], NT0: words[1], NR0: words[2], AR0: words[3],
			NT1: words[4], NR1: words[5], AR1: words[6],
			Variant: Mfkey32Moebius,
		}, nil
	default:
		return Mfkey32Trace{}, fmt.Errorf("%w: expected 5 (mfkey64), 6 (mfkey32) or 7 (mfkey32v2) hex words, got %d", ErrMfkey32Input, len(words))
	}
}

func recognisedMfkeyField(name string) bool {
	switch name {
	case "uid", "nt", "nt0", "nt1", "nr", "nr0", "nr1", "ar", "ar0", "ar1", "at":
		return true
	default:
		return false
	}
}

func splitMfkeyFields(input string) []string {
	return strings.FieldsFunc(input, func(r rune) bool {
		switch r {
		case ' ', '\t', '\n', '\r', ',', ';', '|':
			return true
		default:
			return false
		}
	})
}

func parseHexWord(value string) (uint32, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(strings.TrimPrefix(value, "0x"), "0X")
	if value == "" || len(value) > 8 {
		return 0, errors.New("not a 32-bit hex word")
	}
	parsed, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		return 0, err
	}
	return uint32(parsed), nil
}
