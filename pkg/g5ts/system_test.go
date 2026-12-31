package g5ts

import (
	"context"
	"encoding/json"
	"math"
	"reflect"
	"testing"
)

func TestMaintenancePortSystemResponseTypes(t *testing.T) {
	var sleep SleepParameters
	if err := json.Unmarshal([]byte(`{"switch":{"sleep":"0","wakeup":"0"},"time":{"sleep":"","wakeup":""}}`), &sleep); err != nil {
		t.Fatal(err)
	}
	if sleep.Enabled() || sleep.Time.Sleep == nil || *sleep.Time.Sleep != "" {
		t.Fatalf("unexpected disabled sleep parameters: %#v", sleep)
	}
	if err := json.Unmarshal([]byte(`{"switch":{"sleep":"1","wakeup":"1"},"time":{"sleep":"22:00","wakeup":"06:00"}}`), &sleep); err != nil {
		t.Fatal(err)
	}
	if !sleep.Enabled() {
		t.Fatal("sleep schedule should be enabled")
	}
	for input, expected := range map[string]bool{`1`: true, `"0"`: false} {
		var policy ThermalPolicy
		if err := json.Unmarshal([]byte(`{"current_policy":`+input+`}`), &policy); err != nil {
			t.Fatal(err)
		}
		if policy.Enabled() != expected {
			t.Fatalf("policy %s = %v", input, policy.Enabled())
		}
	}
	var acs ACSInfo
	if err := json.Unmarshal([]byte(`{
		"EnableCWMP":"1", "ServerURL":"http://acs.example.com/tr069", "ServerUsername":"cpe",
		"ServerPassword":"ENCRYPTED", "PeriodicInformEnable":"1", "PeriodicInformInterval":"86400",
		"ConnectionRequestURL":"", "ConnectionRequestUname":"user", "ConnectionRequestPort":"7547"
	}`), &acs); err != nil {
		t.Fatal(err)
	}
	settings := acs.Settings()
	if !settings.EnableCWMP || !settings.PeriodicInformEnable || settings.ConnectionRequestPort != 7547 || settings.PeriodicInformInterval != 86400 {
		t.Fatalf("unexpected ACS settings: %#v", settings)
	}
	tooLarge := uint64(math.MaxUint32 + 1)
	acs.ConnectionRequestPort = &tooLarge
	if acs.Settings().ConnectionRequestPort != 0 {
		t.Fatal("out-of-range request port should convert to zero")
	}
	var nfc NFCInfo
	var telemetry TR069Switch
	if err := json.Unmarshal([]byte(`{"switch":"1","flag":"1"}`), &nfc); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"user_improv":"1"}`), &telemetry); err != nil {
		t.Fatal(err)
	}
	if !maintenanceBool(nfc.Switch) || !maintenanceBool(telemetry.UserImprov) {
		t.Fatal("NFC or telemetry switch was not decoded")
	}
	var apps InstalledApps
	if err := json.Unmarshal([]byte(`{"list_installed":[],"future":"kept"}`), &apps); err != nil {
		t.Fatal(err)
	}
	if len(apps.ListInstalled) != 0 || apps.Extra["future"] != "kept" {
		t.Fatalf("unexpected apps response: %#v", apps)
	}
	if err := json.Unmarshal([]byte(`{"list_installed":""}`), &apps); err != nil || apps.ListInstalled == nil || len(apps.ListInstalled) != 0 {
		t.Fatalf("empty app list = %#v, %v", apps.ListInstalled, err)
	}
	if err := json.Unmarshal([]byte(`{"list_installed":"unknown"}`), &apps); err == nil {
		t.Fatal("non-array app list should fail")
	}
}

func TestMaintenancePortSystemCommands(t *testing.T) {
	interval := uint64(86400)
	for _, test := range []struct {
		command                  UbusCommand
		module, method, expected string
	}{
		{NewGetACSInfoCommand(), "zwrt_tr069.api", "get_acsinfo", `{"moduleName":"web"}`},
		{&ACSInfoChangeCommand{ModuleName: "web", EnableCWMP: true, ServerURL: "http://acs", ServerUsername: "cpe", ServerPassword: "enc1", ConnectionRequestUsername: "req", ConnectionRequestPassword: "enc2", ConnectionRequestPort: 7547, PeriodicInformEnable: true, PeriodicInformInterval: &interval}, "zwrt_tr069.api", "acsinfo_change", `{"moduleName":"web","EnableCWMP":1,"ServerURL":"http://acs","ServerUsername":"cpe","ServerPassword":"enc1","ConnectionRequestUname":"req","ConnectionRequestPassword":"enc2","ConnectionRequestPort":7547,"PeriodicInformEnable":1,"PeriodicInformInterval":86400}`},
		{&SleepParameterGetCommand{}, "zwrt_sleep.parameter", "get", `{}`},
		{&SleepParameterSetCommand{Switch: SleepSwitchArgs{Wakeup: true, Sleep: true}, Time: &SleepTimeArgs{Wakeup: "06:00", Sleep: "22:30"}}, "zwrt_sleep.parameter", "set", `{"switch":{"wakeup":"1","sleep":"1"},"time":{"wakeup":"06:00","sleep":"22:30"}}`},
		{&SleepParameterSetCommand{}, "zwrt_sleep.parameter", "set", `{"switch":{"wakeup":"0","sleep":"0"}}`},
		{&GetThermalPolicyCommand{}, "zwrt_bsp.thermal", "get_policy", `{}`},
		{&SetThermalPolicyCommand{Name: 19}, "zwrt_bsp.thermal", "set_policy", `{"name":19,"action":0}`},
		{NewAppInstallCommand(), "zwrt_appmanage", "install", `{"file":"plugin.ipk"}`},
		{&AppListInstalledCommand{}, "zwrt_appmanage", "list_installed", `{}`},
		{&AppRemoveCommand{File: "x.ipk"}, "zwrt_appmanage", "remove", `{"file":"x.ipk"}`},
		{&SalesRegChangeCommand{ModuleName: "web", Enable: true}, "zwrt_salesreg.api", "salesreg_change", `{"moduleName":"web","enable":1}`},
		{&UserImprovCommand{}, "zwrt_tr098db.api", "user_improv", `{"enable":0}`},
	} {
		if test.command.Module() != test.module || test.command.Method() != test.method || !test.command.Authenticated() {
			t.Errorf("unexpected command identity: %#v", test.command)
		}
		encoded, err := json.Marshal(test.command)
		if err != nil {
			t.Fatal(err)
		}
		if !maintenancePortJSONEqual(encoded, []byte(test.expected)) {
			t.Errorf("%s.%s: got %s want %s", test.module, test.method, encoded, test.expected)
		}
	}
}

func TestMaintenancePortTR069Encryption(t *testing.T) {
	var client *G5tsClient
	client = maintenancePortTestClient(t, func(module, method string, args json.RawMessage) (any, bool) {
		switch method {
		case "get_acsinfo":
			serverPassword, err := client.encrypt("server-plain")
			if err != nil {
				t.Error(err)
			}
			requestPassword, err := client.encrypt("request-plain")
			if err != nil {
				t.Error(err)
			}
			return map[string]any{"EnableCWMP": "1", "ServerPassword": serverPassword, "ConnectionRequestPassword": requestPassword}, true
		case "acsinfo_change":
			var fields map[string]any
			if err := json.Unmarshal(args, &fields); err != nil {
				t.Error(err)
			}
			serverPassword, err := client.decrypt(fields["ServerPassword"].(string))
			if err != nil {
				t.Error(err)
			}
			requestPassword, err := client.decrypt(fields["ConnectionRequestPassword"].(string))
			if err != nil {
				t.Error(err)
			}
			if serverPassword != "new-server" || requestPassword != "new-request" || fields["PeriodicInformEnable"] != float64(1) || fields["PeriodicInformInterval"] != float64(60) {
				t.Errorf("unexpected ACS update: %#v", fields)
			}
			return map[string]any{}, true
		default:
			return nil, false
		}
	}, nil)
	client.aesKeySet = true
	client.aesKey = [32]byte{1, 2, 3, 4}
	info, err := client.TR069ACSInfo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if maintenanceString(info.ServerPassword) != "server-plain" || maintenanceString(info.ConnectionRequestPassword) != "request-plain" {
		t.Fatalf("passwords were not decrypted: %#v", info)
	}
	settings := info.Settings()
	settings.ServerPassword = "new-server"
	settings.ConnectionRequestPassword = "new-request"
	settings.PeriodicInformEnable = true
	settings.PeriodicInformInterval = 60
	if err := client.SetTR069ACS(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
}

func TestMaintenancePortACSSettingsDefaults(t *testing.T) {
	defaults := (ACSInfo{}).Settings()
	if !reflect.DeepEqual(defaults, ACSSettings{}) {
		t.Fatalf("unexpected defaults: %#v", defaults)
	}
}
