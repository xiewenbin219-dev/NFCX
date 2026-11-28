package keys

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BennyThink/NFCX/internal/nfc"
)

func TestCloudSignMatchesTheAndroidApp(t *testing.T) {
	// The app computes md5( md5(nonce+2512) + appid + stime ). With a fixed nonce
	// and timestamp the signature must be reproducible.
	got := cloudSign(49944, "APPID", "1700000000")
	want := md5Hex(md5Hex("52456") + "APPID" + "1700000000")
	if got != want {
		t.Fatalf("cloudSign = %s; want %s", got, want)
	}
	if len(got) != 32 {
		t.Fatalf("signature length = %d; want 32", len(got))
	}
}

func TestCloudAPILookupSendsTheRecoveredRequest(t *testing.T) {
	var received map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		received = map[string]string{}
		for key := range r.PostForm {
			received[key] = r.PostForm.Get(key)
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("A0A1A2A3A4A5\r\nFFFFFFFFFFFF\r\nnot-a-key\r\nA0A1A2A3A4A5"))
	}))
	defer server.Close()

	client := &CloudAPI{
		Endpoint: server.URL,
		AppID:    "TESTAPP",
		HTTP:     server.Client(),
		Nonce:    func() int { return 1234 },
		Now:      func() time.Time { return time.Unix(1700000000, 0) },
	}
	keys, err := client.LookupKeys(context.Background(), []byte{0x60, 0x8a, 0xc3, 0xa1})
	if err != nil {
		t.Fatalf("LookupKeys() error = %v", err)
	}

	if received["appid"] != "TESTAPP" {
		t.Fatalf("appid = %q", received["appid"])
	}
	if received["stime"] != "1700000000" {
		t.Fatalf("stime = %q", received["stime"])
	}
	if received["nonce"] != "1234" {
		t.Fatalf("nonce = %q", received["nonce"])
	}
	if received["content"] != "Key" || received["userid"] != "01" {
		t.Fatalf("content/userid = %q/%q", received["content"], received["userid"])
	}
	if received["data"] != "608AC3A1" {
		t.Fatalf("data = %q; want 608AC3A1", received["data"])
	}
	if received["sign"] != cloudSign(1234, "TESTAPP", "1700000000") {
		t.Fatalf("sign = %q; does not match the documented formula", received["sign"])
	}

	if len(keys) != 2 {
		t.Fatalf("keys = %d; want 2 after dedupe and garbage filtering", len(keys))
	}
	if Describe(keys[0]) != "A0A1A2A3A4A5" || Describe(keys[1]) != "FFFFFFFFFFFF" {
		t.Fatalf("keys = %s, %s", Describe(keys[0]), Describe(keys[1]))
	}
}

func TestCloudAPIReportsServerErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := &CloudAPI{Endpoint: server.URL, AppID: "TESTAPP", HTTP: server.Client()}
	if _, err := client.LookupKeys(context.Background(), []byte{1, 2, 3, 4}); err == nil {
		t.Fatal("a 500 answer must surface as an error")
	} else if !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("error = %v; want it to mention the status", err)
	}
}

func TestCloudAPIRejectsShortUIDs(t *testing.T) {
	client := NewCloudAPI()
	if _, err := client.LookupKeys(context.Background(), []byte{1, 2}); err == nil {
		t.Fatal("a UID shorter than 4 bytes must be rejected")
	}
}

func TestParseCloudKeysKeepsOrderAndDropsJunk(t *testing.T) {
	body := "\n\n FFFFFFFFFFFF \nzzzzzzzzzzzz\n010203040506\n"
	list := parseCloudKeys(body)
	if len(list) != 2 {
		t.Fatalf("keys = %d; want 2", len(list))
	}
	if hex.EncodeToString(list[0][:]) != "ffffffffffff" || hex.EncodeToString(list[1][:]) != "010203040506" {
		t.Fatalf("unexpected order: %v", list)
	}
}

var _ = nfc.Key{}
