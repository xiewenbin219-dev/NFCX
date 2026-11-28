package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/BennyThink/NFCX/internal/keys"
	"github.com/BennyThink/NFCX/internal/workflow"
)

// CloudDictionaryDTO reports the state of the optional large key dictionary
// (PCR532 ships one as key.bin). NFCX never bundles it: it is user-supplied.
type CloudDictionaryDTO struct {
	Path      string `json:"path"`
	Loaded    bool   `json:"loaded"`
	Keys      int    `json:"keys"`
	Limit     int    `json:"limit"`
	Slots     int    `json:"slots"`
	BudgetSec int    `json:"budgetSeconds"`
	Detail    string `json:"detail,omitempty"`
}

type cloudDictionary struct {
	mu     sync.RWMutex
	keys   *keys.CloudKeys
	limit  int
	slots  int
	budget time.Duration
	path   string
	err    string
}

func newCloudDictionary() *cloudDictionary {
	limit := workflow.DefaultCloudLimit
	if value := strings.TrimSpace(os.Getenv("NFCX_CLOUD_TOP")); value != "" {
		if parsed, err := atoiPositive(value); err == nil {
			limit = parsed
		}
	}
	// A dictionary pass must never look like a hang: without an explicit budget
	// the cloud tier gets 90 seconds, then the caller falls through to an attack.
	budget := 90 * time.Second
	if value := strings.TrimSpace(os.Getenv("NFCX_SCAN_BUDGET")); value != "" {
		if seconds, err := atoiPositive(value); err == nil {
			budget = time.Duration(seconds) * time.Second
		}
	}
	cloud := &cloudDictionary{limit: limit, budget: budget}
	if path := cloud.resolvePath(); path != "" {
		cloud.load(path)
	}
	return cloud
}

// resolvePath honours NFCX_CLOUD_KEYS first, then looks for key.bin in the usual
// places so a desktop user can drop the file in and get the fast path without
// configuring anything.
func (c *cloudDictionary) resolvePath() string {
	if path := strings.TrimSpace(os.Getenv("NFCX_CLOUD_KEYS")); path != "" {
		return path
	}
	candidates := make([]string, 0, 8)
	if executable, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(executable), "key.bin"))
	}
	// The application's own data directory is ~/.config/NFCX (upper case, see
	// keyStorePath in service.go), so that is where a user would naturally drop
	// key.bin. Both spellings are accepted because Linux would otherwise treat
	// them as two unrelated directories.
	if dir, err := os.UserConfigDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(dir, "NFCX", "key.bin"),
			filepath.Join(dir, "nfcx", "key.bin"))
	}
	if dir, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(dir, ".local", "share", "NFCX", "key.bin"),
			filepath.Join(dir, ".local", "share", "nfcx", "key.bin"),
			filepath.Join(dir, ".nfcx", "key.bin"))
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}

// splitPaths accepts a comma- or newline-separated list so several dictionaries
// can be merged, mirroring the PCR532 cloud-list picker.
func splitPaths(value string) []string {
	fields := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ';' || r == '\n' })
	paths := make([]string, 0, len(fields))
	for _, field := range fields {
		if trimmed := strings.TrimSpace(field); trimmed != "" {
			paths = append(paths, trimmed)
		}
	}
	return paths
}

func loadMerged(paths []string) (*keys.CloudKeys, error) {
	if len(paths) == 1 {
		return keys.LoadCloudDictionary(paths[0])
	}
	return keys.LoadCloudDictionaries(paths)
}

func (c *cloudDictionary) load(path string) {
	cloud, err := loadMerged(splitPaths(path))
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.keys = nil
		c.path = path
		c.err = err.Error()
		fmt.Fprintf(os.Stderr, "NFCX cloud dictionary: %v\n", err)
		return
	}
	c.keys = cloud
	c.path = path
	c.err = ""
	fmt.Fprintf(os.Stderr, "%s (limit %d, budget %s)\n", cloud.Summary(), c.limit, c.budget)
}

func (c *cloudDictionary) snapshot() (*keys.CloudKeys, int, time.Duration) {
	if c == nil {
		return nil, workflow.DefaultCloudLimit, 0
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.keys, c.limit, c.budget
}

// slotsValue reports the cloud-tier slot cap (default workflow.DefaultCloudSlots).
func (c *cloudDictionary) slotsValue() int {
	if c == nil {
		return workflow.DefaultCloudSlots
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.slots <= 0 {
		return workflow.DefaultCloudSlots
	}
	return c.slots
}

// setSlots changes how many slots the cloud tier may walk.
func (c *cloudDictionary) setSlots(slots int) CloudDictionaryDTO {
	if c == nil {
		return CloudDictionaryDTO{}
	}
	c.mu.Lock()
	c.slots = slots
	c.mu.Unlock()
	return c.status()
}

func (c *cloudDictionary) status() CloudDictionaryDTO {
	if c == nil {
		return CloudDictionaryDTO{Limit: workflow.DefaultCloudLimit, Detail: "cloud dictionary: not configured"}
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	dto := CloudDictionaryDTO{Limit: c.limit, Slots: c.slotsValueLocked(), BudgetSec: int(c.budget / time.Second), Path: c.path, Detail: c.err}
	if c.keys != nil {
		dto.Loaded = true
		dto.Keys = c.keys.Len()
		dto.Detail = c.keys.Summary()
	}
	return dto
}

func (c *cloudDictionary) slotsValueLocked() int {
	if c.slots <= 0 {
		return workflow.DefaultCloudSlots
	}
	return c.slots
}

// setPath swaps the dictionary at runtime; an empty path unloads it.
func (c *cloudDictionary) setPath(path string) (CloudDictionaryDTO, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		c.mu.Lock()
		c.keys = nil
		c.path = ""
		c.err = ""
		c.mu.Unlock()
		return c.status(), nil
	}
	cloud, err := loadMerged(splitPaths(path))
	if err != nil {
		return c.status(), err
	}
	c.mu.Lock()
	c.keys = cloud
	c.path = path
	c.err = ""
	c.mu.Unlock()
	return c.status(), nil
}

// setBudget changes the dictionary time budget (0 means unlimited).
func (c *cloudDictionary) setBudget(budget time.Duration) CloudDictionaryDTO {
	if c == nil {
		return CloudDictionaryDTO{}
	}
	c.mu.Lock()
	c.budget = budget
	c.mu.Unlock()
	return c.status()
}

func (c *cloudDictionary) setLimit(limit int) (CloudDictionaryDTO, error) {
	if limit < 0 {
		return c.status(), fmt.Errorf("cloud key limit must not be negative")
	}
	c.mu.Lock()
	if limit == 0 {
		c.limit = workflow.DefaultCloudLimit
	} else {
		c.limit = limit
	}
	c.mu.Unlock()
	return c.status(), nil
}

func atoiPositive(value string) (int, error) {
	var parsed int
	_, err := fmt.Sscanf(value, "%d", &parsed)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("not a positive integer: %q", value)
	}
	return parsed, nil
}
