package g5ts

import (
	"encoding/json"
	"testing"
)

func TestMaintenancePortUpdateResult(t *testing.T) {
	var result UpdateResult
	if err := json.Unmarshal([]byte(`{"result":2,"errorcode":-1,"reserved":""}`), &result); err != nil {
		t.Fatal(err)
	}
	if result.Result == nil || *result.Result != 2 || result.ErrorCode == nil || *result.ErrorCode != -1 {
		t.Fatalf("update result = %#v", result)
	}
}

func TestMaintenancePortUpdateMeshNodes(t *testing.T) {
	var config DMUpdateConfig
	if err := json.Unmarshal([]byte(`{
		"dm_update_mode":"0", "dm_update_roam_permission":"1",
		"master_device_information":"master,00:11:22:33:44:55,MODEL,V1.0.0B01,version_number_abnormal,version_has_new_optional_software,2014-09-02 11:34:36",
		"slaver_device_information_1":"Slaver,00:11:22:33:44:66,MODEL,V0.0.0B06,no_new_software,version_idle",
		"slaver_device_information_2":"", "slaver_device_information_3":"short,entry"
	}`), &config); err != nil {
		t.Fatal(err)
	}
	if config.DMUpdateMode == nil || *config.DMUpdateMode || !maintenanceBool(config.DMUpdateRoamPermission) {
		t.Fatalf("update config = %#v", config)
	}
	nodes := config.MeshNodes()
	if len(nodes) != 2 {
		t.Fatalf("mesh nodes = %#v", nodes)
	}
	if nodes[0].NodeType != "master" || maintenanceString(nodes[0].Status) != "version_has_new_optional_software" || maintenanceString(nodes[1].NewVersion) != "no_new_software" {
		t.Fatalf("mesh nodes = %#v", nodes)
	}
}

func TestMaintenancePortUpdateCommands(t *testing.T) {
	roaming := false
	for _, test := range []struct {
		command                  UbusCommand
		module, method, expected string
	}{
		{&DMCheckNewVersionCommand{}, "zwrt_zte_dm", "check_new_version", `{}`},
		{&DMBroadcastCheckNewVersionCommand{}, "zwrt_zte_dm", "broadcast_check_new_version", `{}`},
		{&DMConfirmDownloadCommand{}, "zwrt_zte_dm", "confirm_download", `{}`},
		{&DMBroadcastConfirmDownloadCommand{}, "zwrt_zte_dm", "broadcast_confirm_download", `{}`},
		{&DMCancelDownloadCommand{}, "zwrt_zte_dm", "cancel_download", `{}`},
		{&DMBroadcastRefreshDeviceInfoCommand{}, "zwrt_zte_dm", "broadcast_refresh_deviceinfo", `{}`},
		{&DMSetUpdateModeCommand{DMUpdateMode: true, DMUpdateRoamPermission: &roaming}, "zwrt_zte_dm", "set_update_mode", `{"dm_update_mode":"1","dm_update_roam_permission":"0"}`},
		{&DMSetUpdateModeCommand{}, "zwrt_zte_dm", "set_update_mode", `{"dm_update_mode":"0"}`},
		{NewClearUpdateResultCommand(), "zwrt_upd.api", "clear_update_result", `{"moduleName":"web"}`},
		{NewGetUpdateResultCommand(), "zwrt_fota_res.api", "get_update_result", `{"moduleName":"web"}`},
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
