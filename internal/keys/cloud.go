package keys

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/BennyThink/NFCX/internal/nfc"
)

// CloudKeys is a large external key dictionary (the "cloud" list PCR532 ships as
// key.bin: 1.9M raw 6-byte records ordered by popularity). It is kept out of the
// Store's record map on purpose: a scan only needs the first N entries in file
// order, and sorting millions of records per slot would dominate the run time.
type CloudKeys struct {
	path   string
	keys   []nfc.Key
	index  map[nfc.Key]struct{}
	loaded bool
}

// LoadCloudDictionary reads either a raw binary blob of 6-byte records (key.bin)
// or a text dictionary (one 12-hex key per line). Duplicates are dropped while
// preserving the original order, because that order encodes popularity.
func LoadCloudDictionary(path string) (*CloudKeys, error) {
	if path == "" {
		return nil, errors.New("cloud dictionary path is empty")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open cloud dictionary: %w", err)
	}
	defer file.Close()

	head := make([]byte, 512)
	read, _ := io.ReadFull(file, head)
	head = head[:read]
	binary := !looksLikeText(head)

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind cloud dictionary: %w", err)
	}
	cloud := &CloudKeys{path: path, index: make(map[nfc.Key]struct{}, 1<<20)}
	if binary {
		err = cloud.readBinary(file)
	} else {
		err = cloud.readText(file)
	}
	if err != nil {
		return nil, err
	}
	if len(cloud.keys) == 0 {
		return nil, errors.New("cloud dictionary contains no keys")
	}
	cloud.loaded = true
	return cloud, nil
}

// looksLikeText reports whether the head looks like an ASCII dictionary rather
// than packed key bytes. Binary blobs start with FFFFFFFFFFFF, which is not
// printable, so a NUL/control-byte check is enough.
func looksLikeText(head []byte) bool {
	if len(head) == 0 {
		return true
	}
	printable := 0
	for _, value := range head {
		if value == '\n' || value == '\r' || value == '\t' || value == '#' || value == ' ' {
			printable++
			continue
		}
		if value >= 0x20 && value < 0x7f {
			printable++
		}
	}
	return printable*100/len(head) > 90
}

func (c *CloudKeys) readBinary(reader io.Reader) error {
	buffer := make([]byte, 6*4096)
	for {
		read, err := io.ReadFull(reader, buffer)
		if read > 0 {
			for offset := 0; offset+6 <= read; offset += 6 {
				var key nfc.Key
				copy(key[:], buffer[offset:offset+6])
				c.add(key)
			}
		}
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read cloud dictionary: %w", err)
		}
	}
}

func (c *CloudKeys) readText(reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if comment := strings.IndexByte(line, '#'); comment >= 0 {
			line = strings.TrimSpace(line[:comment])
		}
		if line == "" {
			continue
		}
		compact := strings.ReplaceAll(strings.ReplaceAll(line, " ", ""), "\t", "")
		if len(compact) != 12 {
			continue
		}
		decoded, err := hex.DecodeString(compact)
		if err != nil || len(decoded) != 6 {
			continue
		}
		var key nfc.Key
		copy(key[:], decoded)
		c.add(key)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read cloud dictionary: %w", err)
	}
	return nil
}

func (c *CloudKeys) add(key nfc.Key) {
	if _, exists := c.index[key]; exists {
		return
	}
	c.index[key] = struct{}{}
	c.keys = append(c.keys, key)
}

// NewCloudKeysFromList wraps an in-memory key list in the same container the file
// loaders produce, so a per-card answer from the cloud service can be fed to the
// ordinary scan without a temporary file.
func NewCloudKeysFromList(list []nfc.Key) *CloudKeys {
	cloud := &CloudKeys{path: "cloud-api", index: make(map[nfc.Key]struct{}, len(list)), loaded: true}
	for _, key := range list {
		cloud.add(key)
	}
	return cloud
}

// LoadCloudDictionaries merges several dictionaries (PCR532 lets users pick more
// than one cloud key list) into a single ordered set, first file first.
func LoadCloudDictionaries(paths []string) (*CloudKeys, error) {
	merged := &CloudKeys{index: make(map[nfc.Key]struct{}, 1<<20)}
	names := make([]string, 0, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		cloud, err := LoadCloudDictionary(path)
		if err != nil {
			return nil, err
		}
		for _, key := range cloud.keys {
			merged.add(key)
		}
		names = append(names, path)
	}
	if len(merged.keys) == 0 {
		return nil, errors.New("no cloud dictionary entries were loaded")
	}
	merged.path = strings.Join(names, ", ")
	merged.loaded = true
	return merged, nil
}

// Len reports the number of unique keys.
func (c *CloudKeys) Len() int {
	if c == nil {
		return 0
	}
	return len(c.keys)
}

// Path reports the dictionary source for diagnostics.
func (c *CloudKeys) Path() string {
	if c == nil {
		return ""
	}
	return c.path
}

// Top returns the first n keys in file order. The slice aliases internal state,
// so callers must not modify it.
func (c *CloudKeys) Top(n int) []nfc.Key {
	if c == nil || n <= 0 {
		return nil
	}
	if n > len(c.keys) {
		n = len(c.keys)
	}
	return c.keys[:n]
}

// Contains reports whether the dictionary carries the key.
func (c *CloudKeys) Contains(key nfc.Key) bool {
	if c == nil {
		return false
	}
	_, ok := c.index[key]
	return ok
}

// Summary renders a one-line description for logs and diagnostics.
func (c *CloudKeys) Summary() string {
	if c == nil || !c.loaded {
		return "cloud dictionary: not loaded"
	}
	return fmt.Sprintf("cloud dictionary: %d unique keys from %s", len(c.keys), c.path)
}
