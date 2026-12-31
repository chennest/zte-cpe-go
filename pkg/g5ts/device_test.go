package g5ts

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

type maintenancePortTestRPC func(module, method string, args json.RawMessage) (any, bool)

func maintenancePortTestClient(t *testing.T, rpc maintenancePortTestRPC, files http.HandlerFunc) *G5tsClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ubus/" {
			if files == nil {
				http.NotFound(w, r)
				return
			}
			files(w, r)
			return
		}
		var requests []struct {
			ID     int64             `json:"id"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&requests); err != nil || len(requests) != 1 || len(requests[0].Params) != 4 {
			t.Errorf("invalid ubus request: %#v, %v", requests, err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		var module, method string
		if err := json.Unmarshal(requests[0].Params[1], &module); err != nil {
			t.Error(err)
		}
		if err := json.Unmarshal(requests[0].Params[2], &method); err != nil {
			t.Error(err)
		}
		result, ok := rpc(module, method, requests[0].Params[3])
		code := 0
		if !ok {
			code = 3
			result = map[string]any{}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode([]any{map[string]any{
			"jsonrpc": "2.0", "id": requests[0].ID, "result": []any{code, result},
		}}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	client, err := New(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestMaintenancePortRebootSchedule(t *testing.T) {
	var schedule RebootSchedule
	err := json.Unmarshal([]byte(`{
		"reboot_schedule_enable":"1", "reboot_schedule_mode":"1", "reboot_dow":"2",
		"reboot_hour1":"2", "reboot_min1":"2", "reboot_timeframe_hours1":"2",
		"reboot_random_min1":"", "reboot_dod":"1", "reboot_hour2":"2", "reboot_min2":"2",
		"reboot_timeframe_hours2":"2", "reboot_random_min2":""
	}`), &schedule)
	if err != nil {
		t.Fatal(err)
	}
	if schedule.RebootScheduleEnable == nil || !*schedule.RebootScheduleEnable || schedule.RebootDOW == nil || *schedule.RebootDOW != 2 {
		t.Fatalf("unexpected schedule: %#v", schedule)
	}
	if err := schedule.validate(); err != nil {
		t.Fatal(err)
	}
	list := schedule.DeviceInfoList()
	if len(list) != 10 || list["reboot_schedule_enable"] != "1" || list["reboot_timeframe_hours2"] != "2" {
		t.Fatalf("unexpected device info list: %#v", list)
	}
	badDOW := int64(7)
	schedule.RebootDOW = &badDOW
	if schedule.validate() == nil {
		t.Fatal("expected out-of-range weekday to fail")
	}
}

func TestMaintenancePortDeviceResponseTypes(t *testing.T) {
	var version VersionInfo
	if err := json.Unmarshal([]byte(`{"wa_inner_version":"111111111111","web_red_version":"2222","hardware_version":"HW","future_field":7}`), &version); err != nil {
		t.Fatal(err)
	}
	if maintenanceString(version.WAInnerVersion) != "111111111111" || maintenanceString(version.HardwareVersion) != "HW" || version.Extra["future_field"] != json.Number("7") {
		t.Fatalf("unexpected version info: %#v", version)
	}
	encoded, err := json.Marshal(version)
	if err != nil || !strings.Contains(string(encoded), `"future_field":7`) {
		t.Fatalf("extra field was not preserved: %s, %v", encoded, err)
	}
	var power PowerSettings
	if err := json.Unmarshal([]byte(`{"quicken_power_on":"1"}`), &power); err != nil {
		t.Fatal(err)
	}
	if !maintenanceBool(power.QuickenPowerOn) {
		t.Fatal("fast boot should be enabled")
	}
	for input, expected := range map[string]uint8{`"0"`: 0, `"1"`: 2, `"2"`: 3} {
		var status HighTempStatus
		if err := json.Unmarshal([]byte(`{"hightemp_datalimit_status":`+input+`}`), &status); err != nil {
			t.Fatal(err)
		}
		if status.Level() != expected {
			t.Fatalf("status %s: got %d, want %d", input, status.Level(), expected)
		}
	}
}

func TestMaintenancePortDeviceCommands(t *testing.T) {
	for _, test := range []struct {
		command  UbusCommand
		method   string
		expected string
	}{
		{NewRebootCommand(), "device_reboot", `{"moduleName":"web"}`},
		{NewDevicePowerOffCommand(), "device_poweroff", `{"moduleName":"web"}`},
		{NewDeviceResetCommand(), "device_reset", `{"moduleName":"web","resetFlag":0}`},
		{NewDeviceBackupProcCommand(), "device_backup_proc", `{"procType":"web"}`},
		{NewDeviceRestoreProcCommand(), "device_restore_proc", `{"procType":"web"}`},
		{&DeviceManagerGetInfoCommand{DeviceInfoList: []string{"hightemp_datalimit_status"}}, "get_device_info", `{"deviceInfoList":["hightemp_datalimit_status"]}`},
		{&DeviceManagerSetInfoCommand{DeviceInfoList: map[string]any{"quicken_power_on": "1"}}, "set_device_info", `{"deviceInfoList":{"quicken_power_on":"1"}}`},
	} {
		if test.command.Module() != "zwrt_mc.device.manager" || test.command.Method() != test.method || !test.command.Authenticated() {
			t.Errorf("unexpected command identity: %#v", test.command)
		}
		encoded, err := json.Marshal(test.command)
		if err != nil {
			t.Fatal(err)
		}
		if !maintenancePortJSONEqual(encoded, []byte(test.expected)) {
			t.Errorf("%s: got %s want %s", test.method, encoded, test.expected)
		}
	}
}

func TestMaintenancePortBackupRestore(t *testing.T) {
	var mu sync.Mutex
	var methods []string
	client := maintenancePortTestClient(t, func(module, method string, args json.RawMessage) (any, bool) {
		mu.Lock()
		methods = append(methods, method)
		mu.Unlock()
		return map[string]any{}, module == "zwrt_mc.device.manager"
	}, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Referer") == "" {
			t.Error("missing web UI Referer")
		}
		switch r.URL.Path {
		case "/backup/back_parameter":
			_, _ = w.Write([]byte{0, 1, 2, 255})
		case "/cgi-bin/cgi-upload":
			if r.Method != http.MethodPost {
				t.Errorf("upload method = %s", r.Method)
			}
			file, header, err := r.FormFile("filename")
			if err != nil {
				t.Errorf("multipart upload: %v", err)
				http.Error(w, "bad multipart", http.StatusBadRequest)
				return
			}
			defer file.Close()
			if header.Filename != "bad___name.bin" {
				t.Errorf("sanitized filename = %q", header.Filename)
			}
			data, err := io.ReadAll(file)
			if err != nil || string(data) != "backup-data" {
				t.Errorf("uploaded data = %q, %v", data, err)
			}
			_, _ = io.WriteString(w, "checksum sha256sum accepted")
		default:
			http.NotFound(w, r)
		}
	})
	backup, err := client.DownloadConfigBackup(context.Background())
	if err != nil || !reflect.DeepEqual(backup, []byte{0, 1, 2, 255}) {
		t.Fatalf("backup = %v, %v", backup, err)
	}
	if err := client.RestoreConfigBackup(context.Background(), "bad\"\r\nname.bin", []byte("backup-data")); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if !reflect.DeepEqual(methods, []string{"device_backup_proc", "device_restore_proc"}) {
		t.Fatalf("RPC sequence = %v", methods)
	}
}

func maintenancePortJSONEqual(left, right []byte) bool {
	var a, b any
	return json.Unmarshal(left, &a) == nil && json.Unmarshal(right, &b) == nil && reflect.DeepEqual(a, b)
}
