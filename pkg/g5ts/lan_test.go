package g5ts

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestLANRustParsingSamples(t *testing.T) {
	var status RouterStatus
	if err := json.Unmarshal([]byte(`{
		"current_wan_status":"ipv4_ipv6_connected", "opms_wan_mode":"PPP",
		"opms_wan_auto_mode":"AUTO_LTE_GATEWAY", "mwan_wanlan1_link_state":"port_in",
		"mwan_wanlan1_wan_ipaddr":"10.0.0.2", "mwan_wanlan1_linkup_speed":"0",
		"tar_keylog_result":"", "tcpdump_running":"", "modem_log_running":"", "new_field":1
	}`), &status); err != nil {
		t.Fatal(err)
	}
	if flqdStringValue(status.OPMSWANMode) != "PPP" || flqdStringValue(status.MWANWANLAN1LinkState) != "port_in" || status.Extra["new_field"] != json.Number("1") {
		t.Fatalf("unexpected status: %#v", status)
	}

	var counts UserListNum
	if err := json.Unmarshal([]byte(`{"access_total_num":1,"lan_num":1,"wireless_num":0,"offline_num":0,"guest_num_24g":0,"guest_num_5g":0,"guest_num_6g":0}`), &counts); err != nil {
		t.Fatal(err)
	}
	if counts.AccessTotalNum == nil || *counts.AccessTotalNum != 1 || counts.GuestNum6G == nil || *counts.GuestNum6G != 0 {
		t.Fatalf("unexpected counts: %#v", counts)
	}

	devices, err := flqdDecodeLenientList[AccessDevice](json.RawMessage(`{
		"lan_access_list_info":[{
			"ip_address":"192.168.0.2", "mac_address":"AA:BB:CC:DD:EE:FF", "hostname":"host",
			"interface_type":"Ethernet", "address_source":"DHCP", "ipv6_address":"",
			"access_time":"2026-01-01 00:00:00", "duration_time":13745, "dhcp_remain_time":72664,
			"opt125_oui":"", "connected_dev":"eth0.1", "master":"br-lan", "vendor":"", "devtype":"", "is_setted_pctrl":0
		}]
	}`), "lan_access_list_info")
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || flqdStringValue(devices[0].MACAddress) != "AA:BB:CC:DD:EE:FF" || devices[0].DurationTime == nil || *devices[0].DurationTime != 13745 || devices[0].IsSettedPCtrl == nil || *devices[0].IsSettedPCtrl || devices[0].Extra["connected_dev"] != "eth0.1" {
		t.Fatalf("unexpected devices: %#v", devices)
	}
	wireless, err := flqdDecodeLenientList[AccessDevice](json.RawMessage(`{"wireless_access_list_info":[{"ip_address":"192.168.0.3","mac_address":"11:22:33:44:55:66","hostname":"","interface_type":"5G","address_source":"static","ipv6_address":"","access_time":"2022-01-01 03:32:38"}]}`), "wireless_access_list_info")
	if err != nil || len(wireless) != 1 || flqdStringValue(wireless[0].InterfaceType) != "5G" {
		t.Fatalf("unexpected wireless list: %#v, %v", wireless, err)
	}
	offline, err := flqdDecodeLenientList[AccessDevice](json.RawMessage(`{"offline_list_info":""}`), "offline_list_info")
	if err != nil || len(offline) != 0 {
		t.Fatalf("empty offline string should be an empty list: %#v, %v", offline, err)
	}

	arp, err := flqdDecodeLenientList[ARPEntry](json.RawMessage(`{"arptable":[{"ip":"192.168.0.2","hw_type":"0x1","flags":"0x2","mac":"aa:bb:cc:dd:ee:ff","mask":"*","device":"br-lan"}]}`), "arptable")
	if err != nil || len(arp) != 1 || flqdStringValue(arp[0].Device) != "br-lan" {
		t.Fatalf("unexpected ARP table: %#v, %v", arp, err)
	}
	hostnames, err := flqdDecodeLenientList[HostnameOverride](json.RawMessage(`{"devices":[]}`), "devices")
	if err != nil || len(hostnames) != 0 {
		t.Fatalf("unexpected hostnames: %#v, %v", hostnames, err)
	}

	var parameters WANModePara
	if err := json.Unmarshal([]byte(`{
		"opms_wan_mode":"PPP", "error_code":"",
		"pppoe_wan_mode_info":{"username":"","password":"","pppoe_vlan_switch":"","pppoe_vlan_id":"","pppoe_vlan_mode":"","keepalive":"5 30"},
		"static_wan_mode_info":{"ipaddr":"0.0.0.0","netmask":"0.0.0.0","gateway":"0.0.0.0","predns":"0.0.0.0","stbdns":"0.0.0.0"},
		"pppoe_move_info":{"pppoe_move_status":"","pppoe_move_username":"","pppoe_move_password":""},
		"bridge_wan_mode_info":{"wan_ippass_device_type":"","wan_ippass_device_mac":""}
	}`), &parameters); err != nil {
		t.Fatal(err)
	}
	if flqdStringValue(parameters.OPMSWANMode) != "PPP" || flqdStringValue(parameters.PPPoEWANModeInfo.Keepalive) != "5 30" || flqdStringValue(parameters.StaticWANModeInfo.Gateway) != "0.0.0.0" || parameters.PPPoEMoveInfo.PPPoEMoveStatus == nil {
		t.Fatalf("unexpected WAN parameters: %#v", parameters)
	}

	sections, err := flqdUCISections[StaticLease](json.RawMessage(`{
		"cfg02":{".anonymous":true,".type":"host",".name":"cfg02",".index":5,"name":"","mac":"11:22:33:44:55:66","ip":"192.168.0.6"},
		"cfg01":{".anonymous":true,".type":"host",".name":"cfg01",".index":4,"name":"","mac":"AA:BB:CC:DD:EE:FF","ip":"192.168.0.5"}
	}`))
	if err != nil || len(sections) != 2 || sections[0].Name != "cfg01" || flqdStringValue(sections[0].Value.IP) != "192.168.0.5" || len(sections[0].Value.Extra) != 0 {
		t.Fatalf("unexpected UCI sections: %#v, %v", sections, err)
	}
	emptySections, err := flqdUCISections[StaticLease](json.RawMessage(`null`))
	if err != nil || len(emptySections) != 0 {
		t.Fatalf("null UCI values should be empty: %#v, %v", emptySections, err)
	}

	var dhcp RouterDHCPConfig
	if err := json.Unmarshal([]byte(`{"lan_netmask":"255.255.255.0","ignore":"0","zte_start":"192.168.0.100","zte_end":"192.168.0.200","leasetime":"86400"}`), &dhcp); err != nil || flqdStringValue(dhcp.Ignore) != "0" {
		t.Fatalf("unexpected DHCP: %#v, %v", dhcp, err)
	}
	var network RouterNetworkConfig
	if err := json.Unmarshal([]byte(`{"lan_ipaddr":"192.168.0.1","mtu":"1500","mss":"1460","cable_opms_wan_mode":"DHCP","mac_ip_bond_enable":"0"}`), &network); err != nil {
		t.Fatal(err)
	}
	mode, ok := ParseCableMode(flqdStringValue(network.CableOPMSWANMode))
	if network.MACIPBondEnable == nil || *network.MACIPBondEnable || !ok || mode != CableModeDHCP {
		t.Fatalf("unexpected network: %#v", network)
	}
}

func TestLANHelpersAndCommandRustSamples(t *testing.T) {
	if !reflect.DeepEqual(flqdDevicePages(0), []flqdDevicePage{}) || !reflect.DeepEqual(flqdDevicePages(-1), []flqdDevicePage{}) ||
		!reflect.DeepEqual(flqdDevicePages(1), []flqdDevicePage{{1, 64}}) || !reflect.DeepEqual(flqdDevicePages(64), []flqdDevicePage{{1, 64}}) ||
		!reflect.DeepEqual(flqdDevicePages(65), []flqdDevicePage{{1, 64}, {65, 128}}) {
		t.Fatal("device page boundaries changed")
	}
	seconds := "86400"
	oneHour := "3600"
	if flqdDHCPLeaseHours(&seconds) != 24 || flqdDHCPLeaseHours(&oneHour) != 1 || flqdDHCPLeaseHours(nil) != 24 {
		t.Fatal("DHCP lease conversion changed")
	}

	ip, mask, gateway, dns1, dns2 := "10.0.0.2", "255.255.255.0", "10.0.0.1", "1.1.1.1", "8.8.8.8"
	lease := "86400"
	username, encrypted := "user", "enc"
	tests := []struct {
		name, module, method string
		command              UbusCommand
		json                 string
		auth                 bool
	}{
		{"no auth", "zwrt_router.api", "router_get_status_no_auth", &RouterGetStatusNoAuthCommand{}, `{}`, false},
		{"wireless", "zwrt_router.api", "router_wireless_access_list", &RouterWirelessAccessListCommand{StartID: 1, EndID: 64}, `{"start_id":1,"end_id":64}`, true},
		{"offline", "zwrt_router.api", "router_offline_list", &RouterOfflineListCommand{StartID: 65, EndID: 128}, `{"start_id":65,"end_id":128}`, true},
		{"forget", "zwrt_router.api", "router_delete_offline_by_mac", &RouterDeleteOfflineByMACCommand{MACAddress: "AA:BB:CC:DD:EE:FF"}, `{"mac_address":"AA:BB:CC:DD:EE:FF"}`, true},
		{"ARP", "zwrt_router.api", "router_get_arptable", &RouterGetARPTableCommand{}, `{}`, true},
		{"hostnames", "zwrt_router.api", "router_get_modified_lan_hostname", &RouterGetModifiedLANHostnameCommand{}, `{}`, true},
		{"rename", "zwrt_router.api", "router_modify_lan_hostname", &RouterModifyLANHostnameCommand{MAC: "AA:BB:CC:DD:EE:FF", Hostname: "pc"}, `{"mac":"AA:BB:CC:DD:EE:FF","hostname":"pc"}`, true},
		{"LAN on", "zwrt_router.api", "router_set_lan_para", &RouterSetLANParaCommand{IPAddr: "192.168.0.1", Netmask: mask, Ignore: 0, ZTEStart: flqdStringPointer("192.168.0.100"), ZTEEnd: flqdStringPointer("192.168.0.200"), Leasetime: &lease}, `{"ipaddr":"192.168.0.1","netmask":"255.255.255.0","ignore":0,"zte_start":"192.168.0.100","zte_end":"192.168.0.200","leasetime":"86400"}`, true},
		{"LAN off", "zwrt_router.api", "router_set_lan_para", &RouterSetLANParaCommand{IPAddr: "192.168.0.1", Netmask: mask, Ignore: 1}, `{"ipaddr":"192.168.0.1","netmask":"255.255.255.0","ignore":1}`, true},
		{"MTU", "zwrt_router.api", "router_set_wan_mtu", &RouterSetWANMTUCommand{MTU: 1500, MSS: 1460}, `{"mtu":1500,"mss":1460}`, true},
		{"static add", "zwrt_router.api", "router_set_mac_ip_bind", &RouterAddMACIPBindCommand{Action: "add", MAC: "AA:BB:CC:DD:EE:FF", IP: "192.168.0.5", Name: "", Enable: 1}, `{"action":"add","mac":"AA:BB:CC:DD:EE:FF","ip":"192.168.0.5","name":"","enable":1}`, true},
		{"static delete", "zwrt_router.api", "router_set_mac_ip_bind", &RouterDeleteMACIPBindsCommand{Action: "delete", SectionID: []string{"cfg01"}}, `{"action":"delete","section_id":["cfg01"]}`, true},
		{"static switch", "zwrt_router.api", "router_set_mac_ip_bond_switch", &RouterSetMACIPBondSwitchCommand{MACIPBondEnable: 1}, `{"mac_ip_bond_enable":1}`, true},
		{"DHCP mode", "zwrt_router.api", "router_set_dhcp_mode", &RouterSetDHCPModeCommand{}, `{}`, true},
		{"static mode", "zwrt_router.api", "router_set_static_mode", &RouterSetStaticModeCommand{IPAddr: ip, Netmask: mask, Gateway: gateway, PreDNS: dns1, StbDNS: dns2}, `{"ipaddr":"10.0.0.2","netmask":"255.255.255.0","gateway":"10.0.0.1","predns":"1.1.1.1","stbdns":"8.8.8.8"}`, true},
		{"PPPoE mode", "zwrt_router.api", "router_set_pppoe_mode", &RouterSetPPPoEModeCommand{Username: username, Password: encrypted}, `{"username":"user","password":"enc"}`, true},
		{"PPPoE move", "zwrt_router.api", "router_set_pppoe_info_move", &RouterSetPPPoEInfoMoveCommand{}, `{}`, true},
		{"cable DHCP", "zwrt_router.api", "router_set_cable_param_bak", &RouterSetCableParamBakCommand{CableMode: "DHCP"}, `{"cable_mode":"DHCP"}`, true},
		{"cable PPPoE", "zwrt_router.api", "router_set_cable_param_bak", &RouterSetCableParamBakCommand{CableMode: "PPPOE", PPPoEUserName: &username, PPPoEUserPasswd: &encrypted}, `{"cable_mode":"PPPOE","pppoe_user_name":"user","pppoe_user_passwd":"enc"}`, true},
		{"WAN parameters", "zwrt_router.api", "router_get_wan_mode_para", &RouterGetWANModeParaCommand{}, `{}`, true},
		{"WAN mode", "zwrt_router.api", "router_set_wan_mode", &RouterSetWANModeCommand{OPMSWANMode: "LTE_BRIDGE"}, `{"opms_wan_mode":"LTE_BRIDGE"}`, true},
		{"UCI type", "uci", "get", &RouterUCIGetTypeCommand{Config: "firewall", SectionType: "redirect", Filter: map[string]any{"src": "portforward"}}, `{"config":"firewall","type":"redirect","match":{"src":"portforward"}}`, true},
		{"UCI no filter", "uci", "get", &RouterUCIGetTypeCommand{Config: "dhcp", SectionType: "host"}, `{"config":"dhcp","type":"host"}`, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.command.Module() != test.module || test.command.Method() != test.method || test.command.Authenticated() != test.auth {
				t.Fatalf("unexpected command identity: %T", test.command)
			}
			flqdAssertJSON(t, flqdMarshalCommand(t, test.command), []byte(test.json))
		})
	}
}

func TestLANWirelessPagingAndReadLists(t *testing.T) {
	client, mock := newFlqdTestRouter(t, func(call flqdTestCall) any {
		switch call.Method {
		case "router_get_user_list_num":
			return map[string]any{"access_total_num": "65", "offline_num": 0}
		case "router_wireless_access_list":
			var args struct {
				StartID uint32 `json:"start_id"`
			}
			_ = json.Unmarshal(call.Args, &args)
			return map[string]any{"wireless_access_list_info": []any{map[string]any{"ip_address": "192.168.0.2", "duration_time": args.StartID}}}
		case "router_offline_list":
			return map[string]any{"offline_list_info": ""}
		case "router_get_arptable":
			return map[string]any{"arptable": []any{map[string]any{"ip": "192.168.0.2", "device": "br-lan"}}}
		case "router_get_modified_lan_hostname":
			return map[string]any{"devices": []any{}}
		default:
			return map[string]any{}
		}
	})
	ctx := context.Background()
	devices, err := client.LANWirelessDevices(ctx)
	if err != nil || len(devices) != 2 || *devices[1].DurationTime != 65 {
		t.Fatalf("unexpected paged devices: %#v, %v", devices, err)
	}
	offline, err := client.LANOfflineDevices(ctx)
	if err != nil || len(offline) != 0 {
		t.Fatalf("zero offline count must not page: %#v, %v", offline, err)
	}
	arp, err := client.LANARPTable(ctx)
	if err != nil || len(arp) != 1 {
		t.Fatalf("unexpected ARP response: %#v, %v", arp, err)
	}
	if _, err := client.LANHostnameOverrides(ctx); err != nil {
		t.Fatal(err)
	}
	calls := mock.Calls()
	if len(calls) != 6 {
		t.Fatalf("got %d calls, want 6", len(calls))
	}
	flqdAssertCall(t, calls[1], "zwrt_router.api", "router_wireless_access_list", `{"start_id":1,"end_id":64}`)
	flqdAssertCall(t, calls[2], "zwrt_router.api", "router_wireless_access_list", `{"start_id":65,"end_id":128}`)
}

func TestLANSettingsMTUAndDeleteSemantics(t *testing.T) {
	client, mock := newFlqdTestRouter(t, func(call flqdTestCall) any {
		if call.Method == "get" {
			var args struct {
				Section *string `json:"section"`
			}
			_ = json.Unmarshal(call.Args, &args)
			if args.Section != nil && *args.Section == "dhcp" {
				return map[string]any{"values": map[string]any{"lan_netmask": "255.255.255.0", "ignore": "0", "zte_start": "192.168.0.100", "zte_end": "192.168.0.200", "leasetime": "86400"}}
			}
			return map[string]any{"values": map[string]any{"lan_ipaddr": "192.168.0.1", "mtu": "", "mss": "1400", "mac_ip_bond_enable": "1"}}
		}
		return map[string]any{}
	})
	ctx := context.Background()
	settings, err := client.LANSettings(ctx)
	if err != nil || settings.IPAddress != "192.168.0.1" || !settings.DHCPEnabled || settings.LeaseHours != 24 {
		t.Fatalf("unexpected LAN settings: %#v, %v", settings, err)
	}
	settings.DHCPEnabled = false
	if err := client.LANSetSettings(ctx, &settings); err != nil {
		t.Fatal(err)
	}
	mtu, err := client.LANWANMTU(ctx)
	if err != nil || mtu.MTU != 1500 || mtu.MSS != 1400 {
		t.Fatalf("unexpected MTU: %#v, %v", mtu, err)
	}
	if err := client.LANSetWANMTU(ctx, WANMTU{MTU: 1500, MSS: 1460}); err != nil {
		t.Fatal(err)
	}
	before := len(mock.Calls())
	if err := client.LANDeleteStaticLeases(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if len(mock.Calls()) != before {
		t.Fatal("empty static-lease delete must not issue RPC")
	}
	calls := mock.Calls()
	flqdAssertCall(t, calls[2], "zwrt_router.api", "router_set_lan_para", `{"ipaddr":"192.168.0.1","netmask":"255.255.255.0","ignore":1}`)
	flqdAssertCall(t, calls[len(calls)-1], "zwrt_router.api", "router_set_wan_mtu", `{"mtu":1500,"mss":1460}`)
}

func TestLANWANEncryptionAndCableState(t *testing.T) {
	oldInterval := flqdPPPoEMovePollInterval
	flqdPPPoEMovePollInterval = 0
	t.Cleanup(func() { flqdPPPoEMovePollInterval = oldInterval })

	var encryptedPassword, encryptedMovePassword string
	client, mock := newFlqdTestRouter(t, func(call flqdTestCall) any {
		switch call.Method {
		case "router_get_wan_mode_para":
			return map[string]any{
				"opms_wan_mode":       "PPP",
				"pppoe_wan_mode_info": map[string]any{"username": "saved", "password": encryptedPassword},
				"pppoe_move_info":     map[string]any{"pppoe_move_status": "1", "pppoe_move_username": "old-user", "pppoe_move_password": encryptedMovePassword},
			}
		case "get":
			return map[string]any{"values": map[string]any{"cable_opms_wan_mode": "static"}}
		default:
			return map[string]any{}
		}
	})
	var err error
	encryptedPassword, err = flqdEncryptBase64(client, "plain-secret")
	if err != nil {
		t.Fatal(err)
	}
	encryptedMovePassword, err = flqdEncryptBase64(client, "moved-secret")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	parameters, err := client.LANWANModePara(ctx)
	if err != nil || flqdStringValue(parameters.PPPoEWANModeInfo.Password) != "plain-secret" {
		t.Fatalf("PPPoE password was not decrypted: %#v, %v", parameters.PPPoEWANModeInfo.Password, err)
	}
	static := &StaticWANInfo{IPAddr: flqdStringPointer("10.0.0.2"), Netmask: flqdStringPointer("255.255.255.0"), Gateway: flqdStringPointer("10.0.0.1")}
	if err := client.LANSetCableStatic(ctx, static); err != nil {
		t.Fatal(err)
	}
	if err := client.LANSetCablePPPoE(ctx, &PPPoECredentials{Username: "user", Password: "secret"}); err != nil {
		t.Fatal(err)
	}
	if err := client.LANSetWANSource(ctx, WANSourceCable); err != nil {
		t.Fatal(err)
	}
	moved, err := client.LANPPPoEMove(ctx)
	if err != nil || moved.Username != "old-user" || moved.Password != "moved-secret" {
		t.Fatalf("unexpected moved credentials: %#v, %v", moved, err)
	}
	calls := mock.Calls()
	for _, call := range calls {
		if call.Method == "router_set_static_mode" || call.Method == "router_set_pppoe_mode" || call.Method == "router_set_dhcp_mode" {
			t.Fatalf("cable config must only be stored while WAN mode is PPP: %s", call.Method)
		}
		if call.Method == "router_set_cable_param_bak" {
			var args map[string]any
			_ = json.Unmarshal(call.Args, &args)
			if args["cable_mode"] == "PPPOE" {
				ciphertext, _ := args["pppoe_user_passwd"].(string)
				plain, err := client.decrypt(ciphertext)
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(plain))
				if err != nil || string(decoded) != "secret" {
					t.Fatalf("unexpected encrypted PPPoE password: %q, %v", decoded, err)
				}
			}
		}
	}
	flqdAssertCall(t, calls[len(calls)-2], "zwrt_router.api", "router_set_pppoe_info_move", `{}`)
	flqdAssertCall(t, calls[len(calls)-1], "zwrt_router.api", "router_get_wan_mode_para", `{}`)
}

func TestLANNoAuthUsesNullSession(t *testing.T) {
	client, mock := newFlqdTestRouter(t, func(call flqdTestCall) any {
		return map[string]any{"opms_wan_mode": "AUTO", "opms_wan_auto_mode": "AUTO_DHCP"}
	})
	status, err := client.LANRouterStatusNoAuth(context.Background())
	if err != nil || flqdStringValue(status.OPMSWANAutoMode) != "AUTO_DHCP" {
		t.Fatalf("unexpected no-auth status: %#v, %v", status, err)
	}
	calls := mock.Calls()
	if len(calls) != 1 || calls[0].Session != nullSession {
		t.Fatalf("no-auth request did not use null session: %#v", calls)
	}
}
