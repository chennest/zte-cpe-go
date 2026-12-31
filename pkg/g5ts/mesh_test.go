package g5ts

import (
	"context"
	"testing"
)

func TestMeshLenientParsingAndTimeNormalization(t *testing.T) {
	client, _ := newPortMockClient(t, func(call portRPCCall) any {
		switch call.Key() {
		case "zwrt_led.get_nightmode_state":
			return map[string]any{"switch": "0", "starttime": "22:00", "endtime": "7:00", "is_nightmode": 0}
		case "zwrt_led.get_led_mesh_settings":
			return map[string]any{"mesh_count": "1", "mesh_info_list": []any{map[string]any{"mac_address": "AA:BB:CC:DD:EE:FF", "nightmode_switch": "1", "nightmode_start_time": "22:00", "nightmode_end_time": "07:00", "device_name": "node"}}}
		default:
			return map[string]any{}
		}
	})
	ctx := context.Background()
	state, err := client.NightMode(ctx)
	if err != nil || state.Enabled == nil || *state.Enabled || state.EndTime == nil || *state.EndTime != "7:00" {
		t.Fatalf("state = %+v, %v", state, err)
	}
	settings, err := client.LEDMeshSettings(ctx)
	if err != nil || settings.MeshCount == nil || *settings.MeshCount != 1 || len(settings.MeshInfoList) != 1 || settings.MeshInfoList[0].NightModeSwitch == nil || !*settings.MeshInfoList[0].NightModeSwitch {
		t.Fatalf("settings = %+v, %v", settings, err)
	}
	if got, err := NormalizeHHMM("8:5"); err != nil || got != "08:05" {
		t.Fatalf("time = %q, %v", got, err)
	}
	for _, invalid := range []string{"24:00", "x", "22:60"} {
		if _, err := NormalizeHHMM(invalid); err == nil {
			t.Fatalf("accepted invalid time %q", invalid)
		}
	}
}

func TestMeshSettersWireFormat(t *testing.T) {
	client, mock := newPortMockClient(t, func(call portRPCCall) any { return map[string]any{} })
	ctx := context.Background()
	if err := client.MeshRebootNode(ctx, "AA:BB:CC:DD:EE:FF"); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"targetAddr":"AA:BB:CC:DD:EE:FF"}`)
	if err := client.MeshRemoveNode(ctx, "AA:BB:CC:DD:EE:FF"); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"isTest":false,"targetAddr":"AA:BB:CC:DD:EE:FF"}`)
	if err := client.SetNightMode(ctx, true, portPtr("22:0"), portPtr("7:00")); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"switch":"1","starttime":"22:00","endtime":"07:00"}`)
	if err := client.SetNightMode(ctx, false, portPtr("bad"), nil); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"switch":"0"}`)
	before := len(mock.Calls())
	if err := client.SetNightMode(ctx, true, nil, portPtr("07:00")); err == nil {
		t.Fatal("missing start time accepted")
	}
	if len(mock.Calls()) != before {
		t.Fatal("validation failure still sent RPC")
	}
	settings := MeshNodeNightModeSettings{NodeType: MeshNodeTypeRE, MACAddress: "AA:BB:CC:DD:EE:FF", Enabled: true, Start: "22:0", End: "7:00", DeviceName: "node"}
	if err := client.SetMeshNodeNightMode(ctx, settings); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"agent_info":"re,AA:BB:CC:DD:EE:FF,1,22:00,07:00,node;"}`)
	settings.DeviceName = "bad;name"
	if err := client.SetMeshNodeNightMode(ctx, settings); err == nil {
		t.Fatal("delimiter in device name accepted")
	}
}
