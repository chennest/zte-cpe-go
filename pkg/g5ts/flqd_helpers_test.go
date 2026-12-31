package g5ts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
)

type flqdTestCall struct {
	Sequence int
	Session  string
	Module   string
	Method   string
	Args     json.RawMessage
}

type flqdTestRouter struct {
	server *httptest.Server
	mu     sync.Mutex
	calls  []flqdTestCall
}

func newFlqdTestRouter(t *testing.T, response func(flqdTestCall) any) (*G5tsClient, *flqdTestRouter) {
	t.Helper()
	router := &flqdTestRouter{}
	router.server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var requests []struct {
			ID     int64             `json:"id"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(request.Body).Decode(&requests); err != nil || len(requests) != 1 || len(requests[0].Params) != 4 {
			http.Error(writer, fmt.Sprintf("invalid ubus request: %#v, %v", requests, err), http.StatusBadRequest)
			return
		}
		rpc := requests[0]
		call := flqdTestCall{Args: rpc.Params[3]}
		if err := json.Unmarshal(rpc.Params[0], &call.Session); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		if err := json.Unmarshal(rpc.Params[1], &call.Module); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		if err := json.Unmarshal(rpc.Params[2], &call.Method); err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		router.mu.Lock()
		call.Sequence = len(router.calls)
		router.calls = append(router.calls, call)
		router.mu.Unlock()
		result := []any{0}
		if response != nil {
			result = append(result, response(call))
		}
		writer.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(writer).Encode([]any{map[string]any{"jsonrpc": "2.0", "id": rpc.ID, "result": result}}); err != nil {
			t.Errorf("encode mock response: %v", err)
		}
	}))
	t.Cleanup(router.server.Close)
	client, err := New(router.server.URL)
	if err != nil {
		t.Fatalf("new local client: %v", err)
	}
	client.aesKeySet = true
	for index := range client.aesKey {
		client.aesKey[index] = byte(index)
	}
	return client, router
}

func (r *flqdTestRouter) Calls() []flqdTestCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]flqdTestCall, len(r.calls))
	copy(result, r.calls)
	return result
}

func flqdAssertCall(t *testing.T, call flqdTestCall, module, method, expectedArgs string) {
	t.Helper()
	if call.Module != module || call.Method != method {
		t.Fatalf("call %d = %s.%s, want %s.%s", call.Sequence, call.Module, call.Method, module, method)
	}
	flqdAssertJSON(t, call.Args, json.RawMessage(expectedArgs))
}

func flqdAssertJSON(t *testing.T, got, expected []byte) {
	t.Helper()
	decode := func(data []byte) any {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		var result any
		if err := decoder.Decode(&result); err != nil {
			t.Fatalf("invalid JSON %q: %v", data, err)
		}
		return result
	}
	if !reflect.DeepEqual(decode(got), decode(expected)) {
		t.Fatalf("JSON mismatch\n got: %s\nwant: %s", got, expected)
	}
}

func flqdMarshalCommand(t *testing.T, command any) []byte {
	t.Helper()
	data, err := json.Marshal(command)
	if err != nil {
		t.Fatalf("marshal %T: %v", command, err)
	}
	return data
}
