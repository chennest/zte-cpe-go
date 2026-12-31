package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type apnRPCTestCall struct {
	Module string
	Method string
	Args   map[string]any
}

func newAPNMockClient(t *testing.T, handler func(apnRPCTestCall) any) *G5tsClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request []struct {
			Params []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request) != 1 || len(request[0].Params) != 4 {
			http.Error(w, fmt.Sprintf("bad ubus request: %v", err), http.StatusBadRequest)
			return
		}
		call := apnRPCTestCall{Args: make(map[string]any)}
		if err := json.Unmarshal(request[0].Params[1], &call.Module); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := json.Unmarshal(request[0].Params[2], &call.Method); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		decoder := json.NewDecoder(strings.NewReader(string(request[0].Params[3])))
		decoder.UseNumber()
		if err := decoder.Decode(&call.Args); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		response := []any{map[string]any{"jsonrpc": "2.0", "id": 1, "result": []any{0, handler(call)}}}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("encode mock response: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	client := &G5tsClient{
		target:    server.URL + "/",
		client:    server.Client(),
		session:   "apn-mock-session",
		requestID: 1,
		aesKeySet: true,
	}
	for i := range client.aesKey {
		client.aesKey[i] = byte(i)
	}
	return client
}

func TestAPNEntryLenientDecoding(t *testing.T) {
	var entry APNEntry
	data := `{
		"profilename":"Internet","wanapn":"internet.example","username":"user",
		"password":"ENCRYPTED==","pdpType":"3","pppAuthMode":1,"profileId":"auto329",
		"isEnable":true,"cid":0,"isValid":0,"extraInt1":0,"roamingPdpType":"2"
	}`
	if err := json.Unmarshal([]byte(data), &entry); err != nil {
		t.Fatal(err)
	}
	if entry.ProfileID == nil || *entry.ProfileID != "auto329" {
		t.Fatalf("ProfileID = %v", entry.ProfileID)
	}
	if entry.APN == nil || *entry.APN != "internet.example" {
		t.Fatalf("APN = %v", entry.APN)
	}
	if entry.PDPType == nil || *entry.PDPType != 3 {
		t.Fatalf("PDPType = %v", entry.PDPType)
	}
	if entry.AuthMode == nil || *entry.AuthMode != 1 {
		t.Fatalf("AuthMode = %v", entry.AuthMode)
	}
	if entry.Enabled == nil || !*entry.Enabled {
		t.Fatalf("Enabled = %v", entry.Enabled)
	}
	if entry.RoamingPDPType == nil || *entry.RoamingPDPType != 2 {
		t.Fatalf("RoamingPDPType = %v", entry.RoamingPDPType)
	}
	if _, ok := entry.Extra["extraInt1"]; !ok {
		t.Fatalf("Extra = %#v", entry.Extra)
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	var flattened map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &flattened); err != nil {
		t.Fatal(err)
	}
	if string(flattened["extraInt1"]) != "0" || string(flattened["profileId"]) != `"auto329"` {
		t.Fatalf("flattened APN JSON = %s", encoded)
	}
	entry.Extra["profileId"] = json.RawMessage(`"override"`)
	encoded, err = json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"profileId":"auto329"`) {
		t.Fatalf("Extra overrode known profile ID: %s", encoded)
	}

	manual := ManualAPNFromEntry(&entry)
	if manual.ProfileName != "Internet" || manual.PDPType != 3 || manual.AuthMode != 1 {
		t.Fatalf("ManualAPNFromEntry() = %#v", manual)
	}
	if err := manual.Validate(); err != nil {
		t.Fatalf("converted profile is invalid: %v", err)
	}
}

func TestAPNLenientListsAndScalars(t *testing.T) {
	for _, input := range []string{`{}`, `{"apnListArray":null}`, `{"apnListArray":""}`} {
		list, err := decodeAPNList(json.RawMessage(input))
		if err != nil {
			t.Fatalf("decodeAPNList(%s): %v", input, err)
		}
		if list == nil || len(list) != 0 {
			t.Fatalf("decodeAPNList(%s) = %#v, want non-nil empty list", input, list)
		}
	}
	if _, err := decodeAPNList(json.RawMessage(`{"apnListArray":{}}`)); err == nil {
		t.Fatal("object apnListArray unexpectedly accepted")
	}

	var entry APNEntry
	if err := json.Unmarshal([]byte(`{"profileId":42,"username":false,"pdpType":1.9,"pppAuthMode":"bad","isEnable":"off"}`), &entry); err != nil {
		t.Fatal(err)
	}
	if entry.ProfileID == nil || *entry.ProfileID != "42" {
		t.Fatalf("ProfileID = %v", entry.ProfileID)
	}
	if entry.Username == nil || *entry.Username != "0" {
		t.Fatalf("Username = %v", entry.Username)
	}
	if entry.PDPType == nil || *entry.PDPType != 1 {
		t.Fatalf("PDPType = %v", entry.PDPType)
	}
	if entry.AuthMode != nil {
		t.Fatalf("AuthMode = %v, want nil", entry.AuthMode)
	}
	if entry.Enabled == nil || *entry.Enabled {
		t.Fatalf("Enabled = %v", entry.Enabled)
	}
}

func TestManualAPNValidationAndDefaults(t *testing.T) {
	var nilAPN *ManualAPN
	if err := nilAPN.Validate(); err == nil {
		t.Fatal("nil manual APN unexpectedly valid")
	}
	manual := ManualAPN{ProfileName: "x", APN: "internet", PDPType: 4}
	if err := manual.Validate(); err == nil {
		t.Fatal("invalid PDP type accepted")
	}
	manual.PDPType = 1
	if err := manual.Validate(); err != nil {
		t.Fatal(err)
	}
	manual.AuthMode = 3
	if err := manual.Validate(); err == nil {
		t.Fatal("invalid authentication mode accepted")
	}

	if got := ManualAPNFromEntry(nil); got.PDPType != 1 || got.AuthMode != 0 {
		t.Fatalf("nil conversion defaults = %#v", got)
	}
	tooLarge := int64(1 << 40)
	if got := ManualAPNFromEntry(&APNEntry{PDPType: &tooLarge, AuthMode: &tooLarge}); got.PDPType != 1 || got.AuthMode != 0 {
		t.Fatalf("overflow conversion defaults = %#v", got)
	}
}

func TestAddModifyAndSelectAPNWithMock(t *testing.T) {
	var client *G5tsClient
	manualReads := 0
	added := false
	modified := false
	var modeArg any
	var selectedID any
	client = newAPNMockClient(t, func(call apnRPCTestCall) any {
		switch call.Method {
		case "getManuApnList":
			manualReads++
			if manualReads == 1 {
				return map[string]any{"apnListArray": []any{}}
			}
			return map[string]any{"apnListArray": []any{map[string]any{
				"profileId": "manu1", "profilename": " mock \" name ", "wanapn": "internet",
			}}}
		case "addManuApn":
			added = true
			assertAPNWriteArgs(t, client, call.Args, false)
			return map[string]any{}
		case "modifyManuApn":
			modified = true
			assertAPNWriteArgs(t, client, call.Args, true)
			return map[string]any{}
		case "set_apn_mode":
			modeArg = call.Args["apn_mode"]
			return map[string]any{}
		case "enable_manu_apn_id":
			selectedID = call.Args["profileId"]
			return map[string]any{}
		default:
			t.Errorf("unexpected RPC %s.%s", call.Module, call.Method)
			return map[string]any{}
		}
	})

	manual := &ManualAPN{
		ProfileName: " mock \" name ", APN: "internet", PDPType: 3, AuthMode: 1,
		Username: "user + name", Password: "secret / password",
	}
	profileID, err := client.AddManualAPN(context.Background(), manual)
	if err != nil {
		t.Fatal(err)
	}
	if profileID != "manu1" || !added {
		t.Fatalf("AddManualAPN() = %q, added=%v", profileID, added)
	}
	if err := client.ModifyManualAPN(context.Background(), "manu1", manual); err != nil {
		t.Fatal(err)
	}
	if !modified {
		t.Fatal("modify RPC was not called")
	}
	id := "manu1"
	if err := client.SelectAPN(context.Background(), &id); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(modeArg) != "1" || fmt.Sprint(selectedID) != "manu1" {
		t.Fatalf("manual selection mode=%v id=%v", modeArg, selectedID)
	}
	if err := client.SelectAPN(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(modeArg) != "0" {
		t.Fatalf("automatic selection mode=%v", modeArg)
	}
}

func assertAPNWriteArgs(t *testing.T, client *G5tsClient, args map[string]any, modify bool) {
	t.Helper()
	if args["profilename"] != " mock \" name " || args["wanapn"] != "internet" || args["username"] != "user + name" {
		t.Errorf("write string args = %#v", args)
	}
	if fmt.Sprint(args["pdpType"]) != "3" || fmt.Sprint(args["pppAuthMode"]) != "1" {
		t.Errorf("write numeric args = %#v", args)
	}
	password, ok := args["password"].(string)
	if !ok {
		t.Errorf("password type = %T", args["password"])
		return
	}
	decrypted, err := client.decrypt(password)
	if err != nil {
		t.Errorf("request password is not valid encrypted data: %v", err)
		return
	}
	if decrypted != "secret / password" {
		t.Errorf("decrypted request password = %q", decrypted)
	}
	if modify && args["profileId"] != "manu1" {
		t.Errorf("modify profileId = %#v", args["profileId"])
	}
}

func TestAPNDecryptDuplicateAndDeleteGuards(t *testing.T) {
	encrypted := ""
	deleteCalls := 0
	modeCalls := 0
	var client *G5tsClient
	client = newAPNMockClient(t, func(call apnRPCTestCall) any {
		switch call.Method {
		case "getManuApnList":
			return map[string]any{"apnListArray": []any{map[string]any{
				"profileId": "manu1", "profilename": "Existing", "password": encrypted, "isEnable": true,
			}}}
		case "get_apn_mode":
			modeCalls++
			return map[string]any{"apn_mode": 1}
		case "delete_manu_apn":
			deleteCalls++
			return map[string]any{}
		default:
			t.Errorf("unexpected RPC %s", call.Method)
			return map[string]any{}
		}
	})
	var err error
	encrypted, err = client.encrypt("plaintext")
	if err != nil {
		t.Fatal(err)
	}
	profiles, err := client.ManualAPNs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 || profiles[0].Password == nil || *profiles[0].Password != "plaintext" {
		t.Fatalf("decrypted profiles = %#v", profiles)
	}
	_, err = client.AddManualAPN(context.Background(), &ManualAPN{ProfileName: "Existing", PDPType: 1})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate AddManualAPN error = %v", err)
	}
	if err := client.DeleteManualAPN(context.Background(), "manu1"); err == nil || !strings.Contains(err.Error(), "in use") {
		t.Fatalf("active DeleteManualAPN error = %v", err)
	}
	if deleteCalls != 0 || modeCalls != 1 {
		t.Fatalf("guards sent delete=%d calls, mode=%d calls", deleteCalls, modeCalls)
	}
}

func TestActiveAPNAndSettings(t *testing.T) {
	var client *G5tsClient
	var cid any
	client = newAPNMockClient(t, func(call apnRPCTestCall) any {
		switch call.Method {
		case "getApnAtCid":
			cid = call.Args["cid"]
			return map[string]any{"profileId": "", "profilename": "", "wanapn": "", "password": "ciphertext", "pdpType": 0, "pppAuthMode": 0, "isEnable": false}
		case "get_apn_mode":
			return map[string]any{"apn_mode": "1"}
		case "getAutoApnList":
			return map[string]any{"apnListArray": ""}
		case "getManuApnList":
			return map[string]any{"apnListArray": []any{}}
		default:
			t.Errorf("unexpected RPC %s", call.Method)
			return map[string]any{}
		}
	})
	active, err := client.ActiveAPN(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(cid) != "1" || active.Enabled == nil || *active.Enabled || active.PDPType == nil || *active.PDPType != 0 {
		t.Fatalf("ActiveAPN() = %#v, cid=%v", active, cid)
	}
	if active.Password == nil || *active.Password != "ciphertext" {
		t.Fatalf("lossy password = %v", active.Password)
	}
	settings, err := client.GetAPNSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := &APNSettings{ManualMode: true, Auto: []APNEntry{}, Manual: []APNEntry{}}
	if !reflect.DeepEqual(settings, want) {
		t.Fatalf("GetAPNSettings() = %#v, want %#v", settings, want)
	}
}
