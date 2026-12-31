package g5ts

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func fastWLANPolling(t *testing.T) {
	t.Helper()
	oldInitial, oldPoll, oldMesh := wlanInitialDelay, wlanPollInterval, meshPollInterval
	wlanInitialDelay, wlanPollInterval, meshPollInterval = time.Millisecond, time.Millisecond, time.Millisecond
	t.Cleanup(func() { wlanInitialDelay, wlanPollInterval, meshPollInterval = oldInitial, oldPoll, oldMesh })
}

func TestWLANCommandWireFormat(t *testing.T) {
	source := "web"
	command := WLANSetCommand{
		ZTEMBB: &WLANMBBSet{WiFiOnOff: portPtr(true), LBD: portPtr(false)}, SourceModule: &source,
		APs:    map[string]WLANAPSet{"main_2g": {IsTest: portPtr(false), Disabled: portPtr(false), SSID: portPtr("net"), Encryption: portPtr("psk2+ccmp"), Key: portPtr("enc"), PMF: portPtr(true)}},
		Radios: map[string]WLANRadioSet{"radio2": {ACS: portPtr("1")}},
	}
	data, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, data, `{
		"zte_mbb":{"wifi_onoff":"1","lbd":"0"},"source_module":"web",
		"main_2g":{"isTest":false,"disabled":"0","ssid":"net","encryption":"psk2+ccmp","key":"enc","pmf":"1"},
		"radio2":{"acs":"1"}
	}`)
	filter := WLANAPSet{MACFilter: portPtr("allow"), AllowMACList: []string{}}
	data, err = json.Marshal(filter)
	if err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, data, `{"macfilter":"allow","allowmaclist":[]}`)
	if got := WLANCoverageShort.TxPowerPercent(); got != "40" {
		t.Fatalf("coverage = %q", got)
	}
	if got, ok := ParseWLANMACFilterMode("2"); !ok || got != WLANMACFilterDeny {
		t.Fatalf("parse deny = %q, %v", got, ok)
	}
}

func TestWLANReadDecryptionAndLenientValues(t *testing.T) {
	var encryptedKey string
	client, _ := newPortMockClient(t, func(call portRPCCall) any {
		switch call.Key() {
		case "zwrt_wlan.report":
			return map[string]any{"load_status": "idle", "wifi_onoff": "1", "lbd_enable": 1, "radio2": "", "radio5": "radio5-custom", "radio5_disabled": "0"}
		case "zwrt_wlan.iface_report":
			return map[string]any{"ifaces": []any{
				map[string]any{"section_name": "main_2g", "ssid": "TestNet", "hidden": "0", "disabled": 0, "key_encode": encryptedKey, "maxassoc": "32"},
				map[string]any{"section_name": "backhaul_sta", "ssid": "BH", "hidden": "1", "key_encode": "not-ciphertext"},
			}}
		case "zwrt_wlan.wlan_get_key":
			return map[string]any{"wlan_keys": []any{map[string]any{"section_name": "main_2g", "key_encode": encryptedKey}, map[string]any{"key_encode": ""}}}
		case "zwrt_wlan.wlan_uci_get_section":
			return map[string]any{"ssid": 123, "encryption": "sae-mixed", "disabled": "0", "hidden": false, "wifiSyncparasFlag": "1", "wifiDefaultKeyFlag": true, "macfilter": "deny", "acl_list": ""}
		case "zwrt_wlan.get_wps_status":
			return map[string]any{"wifi_wps_status_info": ""}
		case "zwrt_wlan.get_scan_results":
			return map[string]any{"scan_results": []any{map[string]any{"ssid": "up", "rssi": "-40", "ctrl_ch": "2427", "flag": "true"}}}
		case "zwrt_wlan.wlan_get_guest_access_left_time_info", "zwrt_wlan.wlan_get_guest_access_left_time":
			return map[string]any{"wlan_guest_left_time_info": nil}
		case "zwrt_wlan.get_agent_list":
			return map[string]any{"agent_count": "0", "agent_info_list": ""}
		case "zwrt_wlan.get_agent_history":
			return map[string]any{"agent_history_list": "aa:bb:cc:dd:ee:ff, 11:22:33:44:55:66"}
		default:
			t.Errorf("unexpected RPC %s", call.Key())
			return map[string]any{}
		}
	})
	var err error
	encryptedKey, err = client.encrypt("c2VjcmV0") // base64("secret")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	report, err := client.WLANReport(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.WiFiOnOff == nil || !*report.WiFiOnOff || report.Radio5Disabled == nil || *report.Radio5Disabled {
		t.Fatalf("bad report booleans: %+v", report)
	}
	if report.Radio2G() != "radio2" || report.Radio5G() != "radio5-custom" {
		t.Fatalf("radio fallback failed: %+v", report)
	}
	ifaces, err := client.WLANIfaces(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ifaces) != 2 || ifaces[0].Key == nil || *ifaces[0].Key != "secret" || ifaces[0].KeyEncode != nil {
		t.Fatalf("key decode failed: %+v", ifaces)
	}
	if ifaces[1].Key == nil || *ifaces[1].Key != "not-ciphertext" {
		t.Fatalf("lossy iface fallback failed: %+v", ifaces[1])
	}
	keys, err := client.WLANKeys(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys["main_2g"] != "secret" {
		t.Fatalf("keys = %#v", keys)
	}
	ap, err := client.WLANAP(ctx, "main_2g")
	if err != nil {
		t.Fatal(err)
	}
	if ap.SSID == nil || *ap.SSID != "123" || ap.SyncParams == nil || !*ap.SyncParams || ap.DefaultKey == nil || !*ap.DefaultKey || ap.ACLList == nil || len(ap.ACLList) != 0 {
		t.Fatalf("AP decode = %+v", ap)
	}
	wps, err := client.WLANWPSStatus(ctx)
	if err != nil || wps == nil || len(wps) != 0 {
		t.Fatalf("WPS empty string array = %#v, %v", wps, err)
	}
	scans, err := client.WLANScanResults(ctx)
	if err != nil || len(scans) != 1 || scans[0].RSSI == nil || *scans[0].RSSI != -40 || scans[0].Flag == nil || !*scans[0].Flag {
		t.Fatalf("scans = %#v, %v", scans, err)
	}
	guest, err := client.WLANGuestLeftTime(ctx)
	if err != nil || guest == nil || len(guest) != 0 {
		t.Fatalf("guest = %#v, %v", guest, err)
	}
	agents, err := client.MeshAgents(ctx)
	if err != nil || agents.AgentCount == nil || *agents.AgentCount != 0 || agents.AgentInfoList == nil {
		t.Fatalf("agents = %+v, %v", agents, err)
	}
	history, err := client.MeshAgentHistory(ctx)
	if err != nil || strings.Join(history, ",") != "AA:BB:CC:DD:EE:FF,11:22:33:44:55:66" {
		t.Fatalf("history = %#v, %v", history, err)
	}
}

func TestWLANSettersAndPolling(t *testing.T) {
	fastWLANPolling(t)
	client, mock := newPortMockClient(t, func(call portRPCCall) any {
		switch call.Key() {
		case "zwrt_wlan.report":
			return map[string]any{"load_status": "idle", "radio2": "radio2", "radio5": "radio5", "mesh_deploying_status": "success"}
		case "zwrt_wlan.iface_report":
			return map[string]any{"ifaces": []any{map[string]any{"section_name": "main_2g"}, map[string]any{"section_name": "backhaul_5g"}}}
		case "zwrt_wlan.get_wifi_moving_info":
			return map[string]any{"wifi_moving_status": "wifi_moving_success", "ssid": "old"}
		case "zwrt_wlan.set", "zwrt_nfc.zwrt_nfc_wifi_set":
			return map[string]any{}
		default:
			t.Errorf("unexpected RPC %s", call.Key())
			return map[string]any{}
		}
	})
	ctx := context.Background()
	if err := client.SetWLANEnabled(ctx, false, portPtr(true)); err != nil {
		t.Fatal(err)
	}
	calls := mock.Calls()
	assertPortJSON(t, calls[0].Args, `{"zte_mbb":{"wifi_onoff":"0"}}`)
	if calls[1].Key() != "zwrt_wlan.report" {
		t.Fatalf("missing idle poll: %#v", calls)
	}
	if err := client.SetWLANMACFilter(ctx, WLANMACFilterDeny, []string{}); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"main_2g":{"isTest":false,"macfilter":"deny","denymaclist":[]}}`)
	if err := client.SetWLANCountry(ctx, "DE"); err != nil {
		t.Fatal(err)
	}
	calls = mock.Calls()
	assertPortJSON(t, calls[len(calls)-2].Args, `{"radio2":{"isTest":false,"country":"DE"},"radio5":{"isTest":false,"country":"DE"}}`)
	if err := client.StartWPS(ctx, "main_2g", WPSStationPIN("12345678"), true); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"main_2g":{"isTest":false,"wps_action":"sta_pin","wps_sta_pin":"12345678"},"main_5g":{"isTest":false,"wps_action":"sta_pin","wps_sta_pin":"12345678"}}`)
	if err := client.StartMeshDeploy(ctx); err != nil {
		t.Fatal(err)
	}
	moving, err := client.StartWiFiMoving(ctx)
	if err != nil || moving.SSID == nil || *moving.SSID != "old" {
		t.Fatalf("moving = %+v, %v", moving, err)
	}
	if err := client.SetNFCWiFi(ctx, true, 2); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"switch":1,"flag":2}`)
	_, err = client.wlanAPSet(WLANAPSettings{Enabled: true, Encryption: "psk2+ccmp"})
	if err == nil {
		t.Fatal("encrypted AP unexpectedly accepted missing password")
	}
}
