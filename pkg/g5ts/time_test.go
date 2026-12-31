package g5ts

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestMaintenancePortTimeResponseTypes(t *testing.T) {
	var local SysTime
	if err := json.Unmarshal([]byte(`{"localtime":"2026-11-04 01:16:40"}`), &local); err != nil {
		t.Fatal(err)
	}
	parsed, err := local.Parse()
	if err != nil || parsed.Format(systemLocalTimeLayout) != "2026-11-04 01:16:40" {
		t.Fatalf("parsed time = %v, %v", parsed, err)
	}
	var mode SysTimeMode
	if err := json.Unmarshal([]byte(`{"systime_mode":"NITZ"}`), &mode); err != nil {
		t.Fatal(err)
	}
	if maintenanceString(mode.SysTimeMode) != "NITZ" {
		t.Fatalf("mode = %#v", mode)
	}
	var sync SNTPSyncState
	if err := json.Unmarshal([]byte(`{"sntp_syn_done":"0"}`), &sync); err != nil {
		t.Fatal(err)
	}
	if sync.SNTPSyncDone == nil || *sync.SNTPSyncDone {
		t.Fatalf("sync = %#v", sync)
	}
	var emptyRule DSTRule
	if err := json.Unmarshal([]byte(`{}`), &emptyRule); err != nil {
		t.Fatal(err)
	}
	if emptyRule.DSTStart != nil {
		t.Fatal("missing DST start should be nil")
	}
	var rule DSTRule
	if err := json.Unmarshal([]byte(`{"dst_enable":"1","dst_start_time":"5_0_3_02_00_00","dst_end_time":"5_0_10_03_00_00","dst_bias":"01_00_00"}`), &rule); err != nil {
		t.Fatal(err)
	}
	if maintenanceString(rule.DSTStart) != "5_0_3_02_00_00" || maintenanceString(rule.DSTEnd) != "5_0_10_03_00_00" || maintenanceString(rule.DSTBias) != "01_00_00" {
		t.Fatalf("DST rule = %#v", rule)
	}
	var status SNTPStatus
	if err := json.Unmarshal([]byte(`{"systime_mode":"NITZ","syn_done":"1","sntp_db_copied":"1"}`), &status); err != nil {
		t.Fatal(err)
	}
	if !maintenanceBool(status.SyncDone) || !maintenanceBool(status.SNTPDBCopied) {
		t.Fatalf("SNTP status = %#v", status)
	}
}

func maintenancePortSNTPSettings(t *testing.T) SNTPSettings {
	t.Helper()
	var settings SNTPSettings
	if err := json.Unmarshal([]byte(`{
		"time_set_mode":"auto", "timezone":"1-1", "dst_enable":"1",
		"dst_start_time":"5_0_3_02_00_00", "dst_end_time":"5_0_10_03_00_00", "dst_bias":"01_00_00",
		"server0":"pool.ntp.org", "server1":"Other", "server2":"", "server3":"", "server4":"",
		"server_list1":"pool.ntp.org", "server_list2":"time.example.org", "server_list3":"",
		"server_list4":"", "server_list5":"", "server_list6":"", "server_list7":"",
		"other_server0":"", "other_server1":"ntp.example.org", "other_server2":"",
		"other_server3":"", "other_server4":"", "auto_tz_dst_switch":"0"
	}`), &settings); err != nil {
		t.Fatal(err)
	}
	return settings
}

func TestMaintenancePortAutoTimeRoundTrip(t *testing.T) {
	settings := maintenancePortSNTPSettings(t)
	if !maintenanceBool(settings.DSTEnable) {
		t.Fatal("DST setting was not decoded")
	}
	if expected := []string{"pool.ntp.org", "time.example.org"}; !reflect.DeepEqual(settings.ServerList(), expected) {
		t.Fatalf("server list = %v, want %v", settings.ServerList(), expected)
	}
	automatic := NewAutoTimeSettings(settings)
	if automatic.Servers != [3]string{"pool.ntp.org", "ntp.example.org", ""} {
		t.Fatalf("auto servers = %v", automatic.Servers)
	}
	encoded, err := json.Marshal(automatic.command(settings.ServerList()))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["server0"] != "pool.ntp.org" || fields["server1"] != "Other" || fields["other_server1"] != "ntp.example.org" || fields["server2"] != "" || fields["dst_enable"] != "1" {
		t.Fatalf("auto command = %s", encoded)
	}
}

func TestMaintenancePortTimeCommands(t *testing.T) {
	for _, test := range []struct {
		command  UbusCommand
		method   string
		expected string
	}{
		{&GetSysTimeCommand{}, "get_systime", `{}`},
		{&GetSysTimeModeCommand{}, "get_systime_mode", `{}`},
		{&GetSNTPSyncStateCommand{}, "get_sync_state", `{}`},
		{&GetDSTByIndexCommand{DSTTZ: "1-1"}, "get_dst_by_index", `{"dst_tz":"1-1"}`},
		{&SetAutoTimeCommand{Timezone: "1-1", DSTEnable: true, DSTStartTime: "5_0_3_02_00_00", DSTEndTime: "5_0_10_03_00_00", DSTBias: "01_00_00", Server0: "pool.ntp.org", Server1: "Other", OtherServer1: "ntp.example.org"}, "set_auto_time", `{"timezone":"1-1","dst_enable":"1","dst_start_time":"5_0_3_02_00_00","dst_end_time":"5_0_10_03_00_00","dst_bias":"01_00_00","server0":"pool.ntp.org","server1":"Other","server2":"","other_server0":"","other_server1":"ntp.example.org","other_server2":""}`},
		{&SetManualTimeCommand{Year: 2026, Month: 11, Day: 4, Hour: 1, Minute: 2}, "set_manual_time", `{"year":2026,"month":11,"day":4,"hour":1,"minute":2,"second":0}`},
	} {
		if test.command.Module() != "zwrt_sntp" || test.command.Method() != test.method || !test.command.Authenticated() {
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

func TestMaintenancePortManualTimePreservesSeconds(t *testing.T) {
	value := time.Date(2026, time.November, 4, 1, 2, 3, 0, time.FixedZone("local", 8*3600))
	command := &SetManualTimeCommand{Year: value.Year(), Month: int(value.Month()), Day: value.Day(), Hour: value.Hour(), Minute: value.Minute(), Second: value.Second()}
	if command.Second != 3 || command.Hour != 1 {
		t.Fatalf("manual command = %#v", command)
	}
}
