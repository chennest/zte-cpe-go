package g5ts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type ndssExpectedRPC struct {
	Module string
	Method string
	Args   any
	Result any
	Check  func(args map[string]any) error
}

type ndssTestTransport struct {
	t      *testing.T
	calls  []ndssExpectedRPC
	index  int
	client *G5tsClient
}

func ndssNewTestClient(t *testing.T, calls ...ndssExpectedRPC) *G5tsClient {
	t.Helper()
	transport := &ndssTestTransport{t: t, calls: calls}
	client := &G5tsClient{
		target:    "http://router/",
		client:    &http.Client{Transport: transport},
		session:   "test-session",
		requestID: 1,
		aesKey:    ndssTestAESKey(),
		aesKeySet: true,
	}
	transport.client = client
	t.Cleanup(func() {
		if transport.index != len(calls) {
			t.Errorf("ubus calls = %d, want %d (next index %d)", transport.index, len(calls), transport.index)
		}
	})
	return client
}

func ndssTestAESKey() [32]byte {
	var key [32]byte
	for i := range key {
		key[i] = byte(i)
	}
	return key
}

func (t *ndssTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if t.index >= len(t.calls) {
		return nil, fmt.Errorf("unexpected extra ubus call %d", t.index+1)
	}
	expected := t.calls[t.index]
	t.index++

	body, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}
	var rpc []struct {
		JSONRPC string            `json:"jsonrpc"`
		ID      int64             `json:"id"`
		Method  string            `json:"method"`
		Params  []json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(body, &rpc); err != nil {
		return nil, fmt.Errorf("decode test ubus request: %w", err)
	}
	if len(rpc) != 1 || len(rpc[0].Params) != 4 {
		return nil, fmt.Errorf("unexpected test ubus request: %s", body)
	}
	var module, method string
	if err := json.Unmarshal(rpc[0].Params[1], &module); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(rpc[0].Params[2], &method); err != nil {
		return nil, err
	}
	if module != expected.Module || method != expected.Method {
		t.t.Errorf("call %d = %s.%s, want %s.%s", t.index, module, method, expected.Module, expected.Method)
	}
	var args map[string]any
	decoder := json.NewDecoder(bytes.NewReader(rpc[0].Params[3]))
	decoder.UseNumber()
	if err := decoder.Decode(&args); err != nil {
		return nil, err
	}
	if expected.Args != nil && !ndssJSONMatches(expected.Args, rpc[0].Params[3]) {
		t.t.Errorf("call %d args = %s, want %s", t.index, rpc[0].Params[3], ndssMustJSON(expected.Args))
	}
	if expected.Check != nil {
		if err := expected.Check(args); err != nil {
			t.t.Errorf("call %d %s.%s: %v", t.index, module, method, err)
		}
	}

	result := expected.Result
	if result == nil {
		result = map[string]any{}
	}
	responseBody := ndssMustJSON([]map[string]any{{
		"jsonrpc": "2.0",
		"id":      rpc[0].ID,
		"result":  []any{0, result},
	}})
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(string(responseBody))),
		Request:    request,
	}, nil
}

func ndssJSONMatches(expected any, actual json.RawMessage) bool {
	expectedRaw, err := json.Marshal(expected)
	if err != nil {
		return false
	}
	var left, right any
	leftDecoder := json.NewDecoder(bytes.NewReader(expectedRaw))
	leftDecoder.UseNumber()
	rightDecoder := json.NewDecoder(bytes.NewReader(actual))
	rightDecoder.UseNumber()
	if leftDecoder.Decode(&left) != nil || rightDecoder.Decode(&right) != nil {
		return false
	}
	return reflect.DeepEqual(left, right)
}

func ndssMustJSON(value any) []byte {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return encoded
}

func ndssTestEncrypted(t *testing.T, plaintext string) string {
	t.Helper()
	encrypted, err := encryptBase64(ndssTestAESKey(), plaintext)
	if err != nil {
		t.Fatalf("encrypt test value: %v", err)
	}
	return encrypted
}

func ndssCheckDecrypted(t *testing.T, client *G5tsClient, args map[string]any, key, want string) error {
	t.Helper()
	value, ok := args[key].(string)
	if !ok {
		return fmt.Errorf("%s is %T, want encrypted string", key, args[key])
	}
	plain, err := client.decrypt(value)
	if err != nil {
		return fmt.Errorf("decrypt %s: %w", key, err)
	}
	if plain != want {
		return fmt.Errorf("decrypt %s = %q, want %q", key, plain, want)
	}
	return nil
}
