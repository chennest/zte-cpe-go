package g5ts

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAESWireRoundTrip(t *testing.T) {
	var key [32]byte
	for i := range key {
		key[i] = byte(i)
	}
	cipher, err := encryptBase64(key, "IMSI 46001 / 短信")
	if err != nil {
		t.Fatal(err)
	}
	wire, err := base64.StdEncoding.DecodeString(cipher)
	if err != nil {
		t.Fatal(err)
	}
	if len(wire) < 28 {
		t.Fatal("short wire payload")
	}
	plain, err := decryptBase64(key, cipher)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "IMSI 46001 / 短信" {
		t.Fatalf("roundtrip = %q", plain)
	}
	var wrong [32]byte
	if _, err := decryptBase64(wrong, cipher); err == nil {
		t.Fatal("wrong key must fail")
	}
}

func TestSetupEncryptionPKCS1AndCompactPEM(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	compact := "-----BEGIN PUBLIC KEY-----" + base64.StdEncoding.EncodeToString(der) + "-----END PUBLIC KEY-----"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var calls []struct {
			Params []json.RawMessage `json:"params"`
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &calls); err != nil {
			t.Error(err)
		}
		if len(calls) != 1 || len(calls[0].Params) != 4 {
			t.Errorf("bad request: %s", body)
		}
		method := ""
		_ = json.Unmarshal(calls[0].Params[2], &method)
		result := `[0,{}]`
		switch method {
		case "web_crt_get":
			result = fmt.Sprintf(`[0,{"result":%q}]`, compact)
		case "web_http_enstr_set":
			var args struct {
				WebEnstr string `json:"web_enstr"`
			}
			if err := json.Unmarshal(calls[0].Params[3], &args); err != nil {
				t.Error(err)
			}
			blob, err := base64.StdEncoding.DecodeString(args.WebEnstr)
			if err != nil {
				t.Error(err)
			}
			plain, err := rsa.DecryptPKCS1v15(rand.Reader, key, blob)
			if err != nil {
				t.Errorf("the key must use PKCS#1 v1.5: %v", err)
			}
			if len(plain) != 64 {
				t.Errorf("hex AES key length = %d", len(plain))
			}
		}
		_, _ = io.WriteString(w, `[{"jsonrpc":"2.0","id":1,"result":`+result+`}]`)
	}))
	defer server.Close()
	client, err := New(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := setupEncryption(context.Background(), client); err != nil {
		t.Fatal(err)
	}
	if !client.HasEncryption() {
		t.Fatal("missing AES key")
	}
	ciphertext, err := client.encrypt("hello")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := client.decrypt(ciphertext)
	if err != nil || plain != "hello" {
		t.Fatal(plain, err)
	}
}

func TestLenientValues(t *testing.T) {
	if s := stringValue(1.5); s != "1.5" {
		t.Fatal(s)
	}
	if n, ok := intValue("42"); !ok || n != 42 {
		t.Fatal(n, ok)
	}
	for _, input := range []any{"1", 1.0, true, "on", "enabled"} {
		if b, ok := boolValue(input); !ok || !b {
			t.Fatal(input)
		}
	}
}

func TestTypedTransportErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.RawQuery, "missing") {
			t.Fatal("unexpected query")
		}
		_, _ = io.WriteString(w, `[{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"Object not found"}}]`)
	}))
	defer server.Close()
	c, _ := New(server.URL)
	if err := c.call(context.Background(), "test", "missing", nil, nil); !IsNotFound(err) {
		t.Fatalf("want not-found: %v", err)
	}
}
