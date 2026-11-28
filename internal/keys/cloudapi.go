package keys

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BennyThink/NFCX/internal/nfc"
)

// CloudAPI queries PCR532's per-UID key service: the app sends the card UID and
// the server answers with the keys it already knows for that card.
//
// Protocol recovered from the Android app (cn/rrg/rdv/activities/tools/
// NewConsoleActivity.java:1146):
//
//	POST http://api.aec8.com:88/index.php
//	appid=<id>&stime=<unix seconds>&nonce=<random>&sign=<md5>&userid=01
//	&content=Key&data=<UID uppercase>
//	sign = md5( md5(nonce+2512) + appid + stime )
//
// The response body is newline separated 12-digit hex keys.
const (
	// DefaultCloudAPIEndpoint is the service the Android app talks to.
	DefaultCloudAPIEndpoint = "http://api.aec8.com:88/index.php"
	// DefaultCloudAPIAppID is the application identifier the app sends.
	DefaultCloudAPIAppID = "VMkkVJSatj6RLDUs4cgFhUI2kSeNtBVb"
)

// CloudAPI is the per-UID key service client.
type CloudAPI struct {
	// Endpoint is the full URL of the service.
	Endpoint string
	// AppID is the application identifier included in the request.
	AppID string
	// HTTP is optional; a client with a sane timeout is used when nil.
	HTTP *http.Client
	// Nonce is optional; tests use it to make the signature deterministic.
	Nonce func() int
	// Now is optional; tests use it to pin the timestamp.
	Now func() time.Time
}

// NewCloudAPI returns a client with the recovered defaults.
func NewCloudAPI() *CloudAPI {
	return &CloudAPI{
		Endpoint: DefaultCloudAPIEndpoint,
		AppID:    DefaultCloudAPIAppID,
		HTTP:     &http.Client{Timeout: 15 * time.Second},
	}
}

// LookupKeys asks the service for the keys of one card.
//
// The answer is not trusted: callers must verify every key against the card
// before storing it, exactly like the keys NFCX derives itself.
func (c *CloudAPI) LookupKeys(ctx context.Context, uid []byte) ([]nfc.Key, error) {
	if len(uid) < 4 {
		return nil, fmt.Errorf("cloud: card UID has %d bytes, need at least 4", len(uid))
	}
	endpoint := c.Endpoint
	if endpoint == "" {
		endpoint = DefaultCloudAPIEndpoint
	}
	appID := c.AppID
	if appID == "" {
		appID = DefaultCloudAPIAppID
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	nonceSource := rand.New(rand.NewSource(now().UnixNano()))
	nonce := 0
	if c.Nonce != nil {
		nonce = c.Nonce()
	} else {
		nonce = nonceSource.Intn(99999)
	}

	stime := strconv.FormatInt(now().Unix(), 10)
	form := url.Values{}
	form.Set("appid", appID)
	form.Set("stime", stime)
	form.Set("nonce", strconv.Itoa(nonce))
	form.Set("sign", cloudSign(nonce, appID, stime))
	form.Set("userid", "01")
	form.Set("content", "Key")
	form.Set("data", strings.ToUpper(hex.EncodeToString(uid[len(uid)-4:])))

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=utf-8")

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("cloud: lookup failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cloud: service answered HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return nil, fmt.Errorf("cloud: reading answer failed: %w", err)
	}
	return parseCloudKeys(string(body)), nil
}

// cloudSign reproduces the app's signature: md5( md5(nonce+2512) + appid + stime ).
// The app strips dashes from those digests; hex encoding never produces them, so
// hashing the hex string is equivalent.
func cloudSign(nonce int, appID string, stime string) string {
	first := md5Hex(strconv.Itoa(nonce + 2512))
	return md5Hex(first + appID + stime)
}

func md5Hex(text string) string {
	sum := md5.Sum([]byte(text))
	return hex.EncodeToString(sum[:])
}

// parseCloudKeys extracts every 12-digit hex candidate from the answer, keeping
// order and dropping duplicates and anything that is not a key.
func parseCloudKeys(body string) []nfc.Key {
	seen := make(map[nfc.Key]struct{})
	keys := make([]nfc.Key, 0, 16)
	for _, line := range strings.Fields(strings.ReplaceAll(body, "\r", "\n")) {
		candidate := strings.TrimSpace(line)
		if len(candidate) != 12 {
			continue
		}
		key, ok := parseHexKey(candidate)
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

func parseHexKey(text string) (nfc.Key, bool) {
	var key nfc.Key
	for index := 0; index < 6; index++ {
		var value byte
		if _, err := fmt.Sscanf(text[index*2:index*2+2], "%02x", &value); err != nil {
			return key, false
		}
		key[index] = value
	}
	return key, true
}

// Describe renders a key for logs.
func Describe(key nfc.Key) string {
	return strings.ToUpper(hex.EncodeToString(key[:]))
}

// SortKeys orders keys for stable reporting.
func SortKeys(list []nfc.Key) {
	sort.Slice(list, func(i, j int) bool { return Describe(list[i]) < Describe(list[j]) })
}
