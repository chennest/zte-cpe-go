package g5ts

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
)

type portRPCCall struct {
	ID     int64
	Module string
	Method string
	Args   json.RawMessage
}

func (c portRPCCall) Key() string { return c.Module + "." + c.Method }

type portRPCMock struct {
	server *httptest.Server
	mu     sync.Mutex
	calls  []portRPCCall
}

func (m *portRPCMock) Calls() []portRPCCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]portRPCCall(nil), m.calls...)
}
func (m *portRPCMock) Last(t *testing.T) portRPCCall {
	t.Helper()
	calls := m.Calls()
	if len(calls) == 0 {
		t.Fatal("no mocked ubus calls recorded")
	}
	return calls[len(calls)-1]
}

// newPortMockClient never leaves httptest's loopback server. Its handler can
// inspect each exact ubus argument object and return the ubus data payload.
func newPortMockClient(t *testing.T, handler func(portRPCCall) any) (*G5tsClient, *portRPCMock) {
	t.Helper()
	mock := &portRPCMock{}
	mock.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ubus/" {
			t.Errorf("unexpected path %q", r.URL.Path)
			http.Error(w, "bad path", http.StatusNotFound)
			return
		}
		var requests []struct {
			ID     int64             `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&requests); err != nil || len(requests) != 1 || len(requests[0].Params) != 4 {
			t.Errorf("invalid JSON-RPC request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		request := requests[0]
		var module, method string
		if err := json.Unmarshal(request.Params[1], &module); err != nil {
			t.Error(err)
			return
		}
		if err := json.Unmarshal(request.Params[2], &method); err != nil {
			t.Error(err)
			return
		}
		call := portRPCCall{ID: request.ID, Module: module, Method: method, Args: request.Params[3]}
		mock.mu.Lock()
		mock.calls = append(mock.calls, call)
		mock.mu.Unlock()
		payload := any(map[string]any{})
		if handler != nil {
			payload = handler(call)
		}
		response := []any{map[string]any{"jsonrpc": "2.0", "id": call.ID, "result": []any{0, payload}}}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(mock.server.Close)
	client, err := New(mock.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.aesKey = [32]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31}
	client.aesKeySet = true
	client.session = "local-test-session"
	return client, mock
}

func assertPortJSON(t *testing.T, actual json.RawMessage, expected string) {
	t.Helper()
	var got, want any
	if err := json.Unmarshal(actual, &got); err != nil {
		t.Fatalf("invalid actual JSON %q: %v", actual, err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatalf("invalid expected JSON %q: %v", expected, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON mismatch\n got: %s\nwant: %s", actual, expected)
	}
}
func portCommandKey(cmd UbusCommand) string { return fmt.Sprintf("%s.%s", cmd.Module(), cmd.Method()) }
