package attack

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BennyThink/NFCX/internal/nfc"
	runtimebundle "github.com/BennyThink/NFCX/internal/runtime"
)

// The backdoored-nested solver handles cards whose nonce is static but encrypted:
// it enumerates key candidates from the clear nonce, the encrypted nonce and the
// parity bits that leaked on the wire. This is the third-generation card case.
var staticNested1Executable = runtimebundle.Executable{
	ID: "staticnested_1nt", FileName: "staticnested_1nt", WindowsFileName: "staticnested_1nt.exe",
}

// StaticNested1Invocation is everything the backdoored-nested solver needs.
type StaticNested1Invocation struct {
	Card nfc.CardInfo
	// Sector is the sector whose authentication produced the trace.
	Sector byte
	// Nonce is the clear (static) tag nonce.
	Nonce uint32
	// EncryptedNonce is the nonce the tag returned inside the nested session.
	EncryptedNonce uint32
	// Parity holds the four parity bits observed for that encrypted nonce.
	Parity [4]byte
}

// StaticNested1Engine wraps the vendored backdoored-nested solver.
type StaticNested1Engine struct {
	locator    *runtimebundle.Locator
	runner     *processRunner
	invocation StaticNested1Invocation
}

// NewStaticNested1Engine returns a solver bound to one captured trace.
func NewStaticNested1Engine(locator *runtimebundle.Locator, invocation StaticNested1Invocation) *StaticNested1Engine {
	invocation.Card = invocation.Card.Clone()
	return &StaticNested1Engine{locator: locator, runner: newProcessRunner(), invocation: invocation}
}

// Name reports the bundled executable id.
func (e *StaticNested1Engine) Name() string { return staticNested1Executable.ID }

// StaticNested1Path resolves the solver binary.
func StaticNested1Path(locator *runtimebundle.Locator) (string, error) {
	if override := strings.TrimSpace(os.Getenv("NFCX_STATICNESTED1_BIN")); override != "" {
		if _, err := os.Stat(override); err != nil {
			return "", fmt.Errorf("NFCX_STATICNESTED1_BIN: %w", err)
		}
		return override, nil
	}
	if locator != nil {
		if path, err := locator.Resolve(staticNested1Executable); err == nil {
			return path, nil
		}
	}
	for _, candidate := range []string{
		filepath.Join("tools", "staticnested", "out", "staticnested_1nt"),
		filepath.Join("..", "tools", "staticnested", "out", "staticnested_1nt"),
		filepath.Join("..", "..", "tools", "staticnested", "out", "staticnested_1nt"),
		filepath.Join("..", "..", "..", "tools", "staticnested", "out", "staticnested_1nt"),
	} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			if absolute, absErr := filepath.Abs(candidate); absErr == nil {
				return absolute, nil
			}
		}
	}
	return "", fmt.Errorf("backdoored-nested solver is not available in the bundled runtime")
}

// Available reports whether the solver can run.
func (e *StaticNested1Engine) Available(context.Context) error {
	_, err := StaticNested1Path(e.locator)
	return err
}

// Arguments renders the solver command line:
// <uid> <sector> <nt> <nt_enc> <parity errors as four bits>.
func (e *StaticNested1Engine) Arguments() ([]string, error) {
	uid, err := cardUIDWord(e.invocation.Card)
	if err != nil {
		return nil, err
	}
	parity := make([]byte, 4)
	for index := 0; index < 4; index++ {
		observed := e.invocation.Parity[index] & 1
		expected := OddParity8(byte(e.invocation.EncryptedNonce >> uint(24-8*index)))
		// The solver wants the parity *error* bit: what arrived versus what the
		// byte should have carried.
		parity[index] = '0' + (observed ^ expected)
	}
	return []string{
		fmt.Sprintf("%08x", uid),
		fmt.Sprintf("%d", e.invocation.Sector),
		fmt.Sprintf("%08x", e.invocation.Nonce),
		fmt.Sprintf("%08x", e.invocation.EncryptedNonce),
		string(parity),
	}, nil
}

// Run executes the solver and parses its candidates.
func (e *StaticNested1Engine) Run(ctx context.Context, request AttackRequest, emit func(AttackEvent)) (AttackResult, error) {
	result := AttackResult{Engine: e.Name(), ExitCode: -1}
	args, err := e.Arguments()
	if err != nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), Detail: err.Error(), Cause: err}
	}
	path, err := StaticNested1Path(e.locator)
	if err != nil {
		return result, &Error{Code: CodeUnavailable, Engine: e.Name(), Detail: err.Error(), Cause: err}
	}
	if emit != nil {
		emit(AttackEvent{Engine: e.Name(), State: StateStarting, Message: "solving backdoored nested trace"})
	}
	// The solver writes its candidates to keys_<uid>_<sector>_<nt>.dic rather than
	// stdout, so it runs inside a scratch directory we own and we read that file.
	workDir, dirErr := os.MkdirTemp("", "nfcx-staticnested1-")
	if dirErr != nil {
		return result, &Error{Code: CodeTemporary, Engine: e.Name(), Detail: dirErr.Error(), Cause: dirErr}
	}
	defer os.RemoveAll(workDir)
	process, runErr := e.runner.run(ctx, e.Name(), command{Path: path, Args: args, Dir: workDir}, nil)
	result.ExitCode = process.ExitCode
	result.Stdout = process.Stdout
	result.Stderr = process.Stderr
	if runErr != nil {
		return result, enrichEngineError(runErr, result)
	}
	uid, uidErr := cardUIDWord(e.invocation.Card)
	if uidErr != nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), Detail: uidErr.Error(), Cause: uidErr}
	}
	dictionary := filepath.Join(workDir, fmt.Sprintf("keys_%08x_%02d_%08x.dic", uid, e.invocation.Sector, e.invocation.Nonce))
	content, readErr := os.ReadFile(dictionary)
	if readErr != nil {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), ExitCode: result.ExitCode,
			Detail: "solver did not produce a candidate dictionary: " + readErr.Error(), Cause: readErr}
	}
	keys := parseDictionaryKeys(string(content))
	if len(keys) == 0 {
		return result, &Error{Code: CodeValidation, Engine: e.Name(), ExitCode: result.ExitCode,
			Detail: "solver produced an empty candidate dictionary"}
	}
	result.Keys = keys
	result.Validated = true
	if emit != nil {
		emit(AttackEvent{Engine: e.Name(), State: StateValidatingResult, Message: fmt.Sprintf("solver reported %d candidate key(s)", len(keys))})
	}
	return result, nil
}

// parseDictionaryKeys reads one 12-digit hex key per line, keeping order.
func parseDictionaryKeys(content string) []nfc.Key {
	seen := make(map[nfc.Key]struct{})
	keys := make([]nfc.Key, 0, 64)
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if len(line) != 12 {
			continue
		}
		key, ok := parseHexKey12(line)
		if !ok {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	return keys
}

func parseHexKey12(text string) (nfc.Key, bool) {
	var key nfc.Key
	for index := 0; index < 6; index++ {
		high, ok1 := hexNibble(text[index*2])
		low, ok2 := hexNibble(text[index*2+1])
		if !ok1 || !ok2 {
			return key, false
		}
		key[index] = high<<4 | low
	}
	return key, true
}

func hexNibble(value byte) (byte, bool) {
	switch {
	case value >= '0' && value <= '9':
		return value - '0', true
	case value >= 'a' && value <= 'f':
		return value - 'a' + 10, true
	case value >= 'A' && value <= 'F':
		return value - 'A' + 10, true
	default:
		return 0, false
	}
}

var _ = regexp.MustCompile
