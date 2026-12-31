package g5ts

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMaintenancePortDiagnosticsResponseTypes(t *testing.T) {
	var syslog SyslogConfig
	if err := json.Unmarshal([]byte(`{"syslog_level":"4","keylog_get_type":"","zte_after_sales_improv_switch":"1"}`), &syslog); err != nil {
		t.Fatal(err)
	}
	if maintenanceString(syslog.SyslogLevel) != "4" || !maintenanceBool(syslog.ZTEAfterSalesImprovSwitch) {
		t.Fatalf("syslog = %#v", syslog)
	}
	var watchdog WatchdogConfig
	if err := json.Unmarshal([]byte(`{"enable":"1","url":"8.8.8.8","ping_times":"5","time_gap":"10"}`), &watchdog); err != nil {
		t.Fatal(err)
	}
	if watchdog.PingTimes == nil || *watchdog.PingTimes != 5 || !maintenanceBool(watchdog.Enable) {
		t.Fatalf("watchdog = %#v", watchdog)
	}
	var license LicenseCheck
	if err := json.Unmarshal([]byte(`{"result":1,"expire_time":"2024-08-15 15:44:50"}`), &license); err != nil {
		t.Fatal(err)
	}
	if license.Result == nil || *license.Result != 1 {
		t.Fatalf("license = %#v", license)
	}
	if TcpdumpWANInternet.String() != "wan_internet" || KeyLogSecurity.String() != "security" {
		t.Fatal("unexpected diagnostic enum value")
	}
}

func TestMaintenancePortDiagnosticCommands(t *testing.T) {
	url := "8.8.8.8"
	pingTimes, gap, size := uint32(5), uint32(10), uint32(128)
	ifName := "lan"
	for _, test := range []struct {
		command  UbusCommand
		method   string
		expected string
	}{
		{&RouterSetPingDiagnoseCommand{PingTarget: "example.com", PingAction: "check"}, "router_set_ping_diagnose", `{"ping_target":"example.com","ping_action":"check"}`},
		{&RouterSetTracerouteDiagnoseCommand{TracerouteAction: "clear"}, "router_set_traceroute_diagnose", `{"traceroute_target":"","traceroute_action":"clear"}`},
		{&RouterGetSyslogCommand{KeyLogType: maintenanceStringPointer("all")}, "router_get_syslog", `{"keylog_type":"all"}`},
		{&RouterGetSyslogCommand{TarKeyLog: maintenanceStringPointer("tar")}, "router_get_syslog", `{"tar_keylog":"tar"}`},
		{&RouterGetSyslogCommand{ClearFilterKeyLog: maintenanceStringPointer("clear")}, "router_get_syslog", `{"clear_filter_keylog":"clear"}`},
		{&RouterSetSyslogCommand{SyslogLevel: "4"}, "router_set_syslog", `{"syslog_level":"4"}`},
		{&RouterAfterSalesSaveLogCommand{Enable: true}, "router_after_sales_save_log", `{"enable":1}`},
		{&RouterSetWatchdogCommand{}, "router_set_watchdog", `{"enable":0}`},
		{&RouterSetWatchdogCommand{Enable: true, URL: &url, PingTimes: &pingTimes, TimeGap: &gap}, "router_set_watchdog", `{"enable":1,"url":"8.8.8.8","ping_times":5,"time_gap":10}`},
		{&RouterWebUICatchModemLogCommand{Action: 1}, "router_webui_catch_modemlog", `{"action":1}`},
		{&RouterWebUICatchTcpdumpCommand{Action: 1, IfName: &ifName, Size: &size}, "router_webui_catch_tcpdump", `{"action":1,"ifname":"lan","size":128}`},
		{&RouterWebUICatchTcpdumpCommand{}, "router_webui_catch_tcpdump", `{"action":0}`},
		{&RouterWebUICatchLogCheckKeyCommand{KeyValue: "KEY"}, "router_webui_catchlog_check_key", `{"keyvalue":"KEY"}`},
	} {
		if test.command.Module() != "zwrt_router.api" || test.command.Method() != test.method || !test.command.Authenticated() {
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

func TestMaintenancePortDiagnosticLogDownload(t *testing.T) {
	polls := 0
	client := maintenancePortTestClient(t, func(module, method string, args json.RawMessage) (any, bool) {
		switch method {
		case "router_get_syslog":
			return map[string]any{}, maintenancePortJSONEqual(args, []byte(`{"tar_keylog":"tar"}`))
		case "router_get_status":
			polls++
			if polls == 1 {
				return map[string]any{"tar_keylog_result": ""}, true
			}
			return map[string]any{"tar_keylog_result": "complete", "tar_keylog_name": "keylogs.tar"}, true
		default:
			return nil, false
		}
	}, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("_") == "" {
			t.Error("log download omitted cache-busting query")
		}
		if r.URL.Path == "/log/keylog/keylogs.tar" {
			_, _ = w.Write([]byte("archive"))
			return
		}
		http.NotFound(w, r)
	})
	name, data, err := client.diagDownloadKeyLogs(context.Background(), time.Millisecond, time.Second)
	if err != nil || name != "keylogs.tar" || string(data) != "archive" || polls != 2 {
		t.Fatalf("archive = %q, %q, %v after %d polls", name, data, err, polls)
	}
}

func TestMaintenancePortDiagnosticArchiveNameValidation(t *testing.T) {
	client := maintenancePortTestClient(t, func(module, method string, args json.RawMessage) (any, bool) {
		if method == "router_get_syslog" {
			return map[string]any{}, true
		}
		return map[string]any{"tar_keylog_result": "complete", "tar_keylog_name": "../secret"}, true
	}, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unsafe archive name caused file request: %s", r.URL.String())
		http.NotFound(w, r)
	})
	_, _, err := client.diagDownloadKeyLogs(context.Background(), 0, time.Second)
	if err == nil || !strings.Contains(err.Error(), "unexpected key log archive name") {
		t.Fatalf("expected archive name rejection, got %v", err)
	}
}

func TestMaintenancePortPingLogAndWatchdogVerification(t *testing.T) {
	var methods []string
	client := maintenancePortTestClient(t, func(module, method string, args json.RawMessage) (any, bool) {
		methods = append(methods, method)
		switch method {
		case "router_set_watchdog":
			var fields map[string]any
			if err := json.Unmarshal(args, &fields); err != nil {
				t.Error(err)
			}
			if fields["enable"] != float64(1) || fields["url"] != "8.8.8.8" || fields["ping_times"] != float64(5) || fields["time_gap"] != float64(10) {
				t.Errorf("watchdog args = %s", args)
			}
			return map[string]any{}, true
		case "get":
			return map[string]any{"values": map[string]any{"enable": "1", "url": "8.8.8.8"}}, true
		default:
			return nil, false
		}
	}, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/log/PingMessages" || r.URL.Query().Get("_") == "" {
			t.Errorf("unexpected ping log request: %s", r.URL.String())
		}
		_, _ = w.Write([]byte{'p', 'o', 'n', 'g', 0xff})
	})
	log, err := client.DiagPingLog(context.Background())
	if err != nil || log != "pong�" {
		t.Fatalf("ping log = %q, %v", log, err)
	}
	settings := WatchdogSettings{Enabled: true, URL: "8.8.8.8", PingTimes: 5, TimeGap: 10}
	if err := client.diagSetWatchdog(context.Background(), settings, 0); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(methods, []string{"router_set_watchdog", "get"}) {
		t.Fatalf("watchdog RPC sequence = %v", methods)
	}
}
