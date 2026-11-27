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

// The static-nested solvers are offline: they take captured (plaintext nonce,
// keystream) pairs and print candidate keys. They never open a reader, so this
// adapter has no device requirement and works even with the reader released.
var staticNestedExecutable = runtimebundle.Executable{
	ID: "staticnested_2nt", FileName: "staticnested_2nt", WindowsFileName: "staticnested_2nt.exe",
}

// staticNestedCandidateRE matches the tool's candidate lines: "[ 1 ] ffffffffff01".
// The vendored sources colour the key, so ANSI escapes are stripped first.
var (
	staticNestedCandidateRE = regexp.MustCompile(`(?m)^\s*\[\s*\d+\s*\]\s*([0-9a-fA-F]{12})\s*$`)
	ansiEscapeRE            = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")
)

// ErrStaticNestedInput reports malformed nonce material.
var ErrStaticNestedInput = errors.New("static nested input is invalid")

// StaticNestedPair is one captured authentication sample: the card nonce in the
// clear plus the 32-bit keystream recovered for it.
type StaticNestedPair struct {
	Nonce     uint32
	Keystream uint32
}

// StaticNestedInvocation is everything the offline solver needs.
type StaticNestedInvocation struct {
	Card  nfc.CardInfo
	Pairs []StaticNestedPair
}

// StaticNestedEngine wraps the vendored Proxmark3 static-nonce solver.
type StaticNestedEngine struct {
	locator    *runtimebundle.Locator
	runner     *processRunner
	invocation StaticNestedInvocation
}

// NewStaticNestedEngine returns an engine bound to one card and nonce set.
func NewStaticNestedEngine(locator *runtimebundle.Locator, invocation StaticNestedInvocation) *StaticNestedEngine {
	invocation.Card = invocation.Card.Clone()
	invocation.Pairs = append([]StaticNestedPair(nil), invocation.Pairs...)
	return &StaticNestedEngine{locator: locator, runner: newProcessRunner(), invocation: invocation}
}

// Name reports the bundled executable id used in events and diagnostics.
func (e *StaticNestedEngine) Name() string { return staticNestedExecutable.ID }

// StaticNestedPath resolves the solver for diagnostics and tests.
func StaticNestedPath(locator *runtimebundle.Locator) (string, error) {
	if override := strings.TrimSpace(os.Getenv("NFCX_STATICNESTED_BIN")); override != "" {
		if _, err := os.Stat(override); err != nil {
			return "", fmt.Errorf("NFCX_STATICNESTED_BIN: %w", err)
		}
		return override, nil
	}
	if locator != nil {
		if path, err := locator.Resolve(staticNestedExecutable); err == nil {
			return path, nil
		}
	}
	// Development fallback: the in-tree build output of tools/staticnested.
	candidates := []string{
		filepath.Join("tools", "staticnested", "out", "staticnested_2nt"),
		filepath.Join("..", "tools", "staticnested", "out", "staticnested_2nt"),
		filepath.Join("..", "..", "tools", "staticnested", "out", "staticnested_2nt"),
		filepath.Join("..", "..", "..", "tools", "staticnested", "out", "staticnested_2nt"),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			absolute, absErr := filepath.Abs(candidate)
			if absErr != nil {
				continue
			}
			return absolute, nil
		}
	}
	return "", errors.New("static-nested solver is not available in the bundled runtime")
}

// Available reports whether the solver can be executed.
func (e *StaticNestedEngine) Available(context.Context) error {
	_, err := StaticNestedPath(e.locator)
	return err
}

// Arguments renders the solver's command line for the configured invocation.
func (e *StaticNestedEngine) Arguments() ([]string, error) {
	if len(e.invocation.Pairs) != 2 {
		return nil, fmt.Errorf("%w: exactly two nonce pairs are required", ErrStaticNestedInput)
	}
	uid, err := cardUIDWord(e.invocation.Card)
	if err != nil {
		return nil, err
	}
	return []string{
		fmt.Sprintf("%08x", uid),
		fmt.Sprintf("%08x", e.invocation.Pairs[0].Nonce),
		fmt.Sprintf("%08x", e.invocation.Pairs[0].Keystream),
		fmt.Sprintf("%08x", e.invocation.Pairs[1].Nonce),
		fmt.Sprintf("%08x", e.invocation.Pairs[1].Keystream),
	}, nil
}

// Run executes the offline solver and parses candidate keys.
func (e *StaticNestedEngine) Run(ctx context.Context, request AttackRequest, emit func(AttackEvent)) (AttackResult, error) {
	result := AttackResult{Engine: e.Name(), ExitCode: -1}
	if ctx == nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), ExitCode: -1, Detail: "static nested context is required"}
	}
	args, err := e.Arguments()
	if err != nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), ExitCode: -1, Detail: err.Error(), Cause: err}
	}
	path, err := StaticNestedPath(e.locator)
	if err != nil {
		return result, &Error{Code: CodeUnavailable, Engine: e.Name(), ExitCode: -1, Detail: err.Error(), Cause: err}
	}
	if emit != nil {
		emit(AttackEvent{Engine: e.Name(), State: StateStarting, Message: "solving captured static nonces"})
	}
	timeout := request.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// The solver allocates its own workspace; an empty Dir means "inherit".
	process, runErr := e.runner.run(runCtx, e.Name(), command{Path: path, Args: args}, nil)
	result.ExitCode = process.ExitCode
	result.StartedAt = process.StartedAt
	result.FinishedAt = process.EndedAt
	result.Stdout = process.Stdout
	result.Stderr = process.Stderr
	if runErr != nil {
		return result, enrichEngineError(runErr, result)
	}
	keys, parseErr := ParseStaticNestedCandidates(process.Stdout)
	if parseErr != nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), ExitCode: result.ExitCode, Detail: parseErr.Error(), Cause: parseErr}
	}
	result.Keys = keys
	result.Validated = true
	if emit != nil {
		emit(AttackEvent{Engine: e.Name(), State: StateValidatingResult, Message: fmt.Sprintf("solver reported %d candidate key(s)", len(keys))})
	}
	return result, nil
}

// ParseStaticNestedCandidates extracts candidate keys from solver output.
func ParseStaticNestedCandidates(stdout []byte) ([]nfc.Key, error) {
	plain := ansiEscapeRE.ReplaceAll(stdout, nil)
	matches := staticNestedCandidateRE.FindAllSubmatch(plain, -1)
	if len(matches) == 0 {
		return nil, errors.New("solver produced no candidate keys")
	}
	seen := make(map[nfc.Key]struct{}, len(matches))
	keys := make([]nfc.Key, 0, len(matches))
	for _, match := range matches {
		decoded, err := hex.DecodeString(string(match[1]))
		if err != nil || len(decoded) != 6 {
			continue
		}
		var key nfc.Key
		copy(key[:], decoded)
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil, errors.New("solver output contained no usable key")
	}
	return keys, nil
}

// ParseStaticNestedInput accepts either one line of five fields
//
//	uid nt1 ks1 nt2 ks2
//
// or two lines of three fields, one pair each:
//
//	uid nt1 ks1
//	uid nt2 ks2
//
// Values are 32-bit hex with an optional 0x prefix; # starts a comment.
func ParseStaticNestedInput(value string) (nfc.CardInfo, []StaticNestedPair, error) {
	var card nfc.CardInfo
	pairs := make([]StaticNestedPair, 0, 2)
	fail := func(format string, args ...any) (nfc.CardInfo, []StaticNestedPair, error) {
		return card, nil, fmt.Errorf("%w: "+format, append([]any{ErrStaticNestedInput}, args...)...)
	}
	parseWord := func(field string) (uint32, bool) {
		parsed, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(field), "0x"), 16, 32)
		return uint32(parsed), err == nil
	}
	applyUID := func(word uint32) {
		card.UID = []byte{byte(word >> 24), byte(word >> 16), byte(word >> 8), byte(word)}
	}
	for _, line := range strings.Split(value, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if comment := strings.IndexByte(line, '#'); comment >= 0 {
			line = strings.TrimSpace(line[:comment])
		}
		fields := strings.Fields(strings.ReplaceAll(line, ",", " "))
		switch len(fields) {
		case 5:
			words := make([]uint32, 5)
			for index, field := range fields {
				parsed, ok := parseWord(field)
				if !ok {
					return fail("%q is not a 32-bit hex value", field)
				}
				words[index] = parsed
			}
			applyUID(words[0])
			pairs = append(pairs,
				StaticNestedPair{Nonce: words[1], Keystream: words[2]},
				StaticNestedPair{Nonce: words[3], Keystream: words[4]})
		case 3:
			uid, ok := parseWord(fields[0])
			if !ok {
				return fail("%q is not a 32-bit hex value", fields[0])
			}
			nonce, ok := parseWord(fields[1])
			if !ok {
				return fail("%q is not a 32-bit hex value", fields[1])
			}
			keystream, ok := parseWord(fields[2])
			if !ok {
				return fail("%q is not a 32-bit hex value", fields[2])
			}
			applyUID(uid)
			pairs = append(pairs, StaticNestedPair{Nonce: nonce, Keystream: keystream})
		default:
			return fail("each line needs 3 (uid nt ks) or 5 (uid nt1 ks1 nt2 ks2) fields, got %d", len(fields))
		}
	}
	if len(pairs) != 2 {
		return fail("exactly two nonce pairs are required, got %d", len(pairs))
	}
	return card, pairs, nil
}

// cardUIDWord renders the first four UID bytes as the solver's uid word.
func cardUIDWord(card nfc.CardInfo) (uint32, error) {
	if len(card.UID) < 4 {
		return 0, fmt.Errorf("%w: card UID is shorter than four bytes", ErrStaticNestedInput)
	}
	return uint32(card.UID[0])<<24 | uint32(card.UID[1])<<16 | uint32(card.UID[2])<<8 | uint32(card.UID[3]), nil
}
