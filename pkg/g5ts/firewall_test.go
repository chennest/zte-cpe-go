package g5ts

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestFirewallRustParsingSamples(t *testing.T) {
	var isolate WiFiIsolate
	if err := json.Unmarshal([]byte(`{
		"wifi_isolate_enable": 1, "main_guest_enable": 1, "lan_wifi_main_enable": 0,
		"lan_wifi_guest_enable": 0, "wifimain24_wifimain5_enable": 0,
		"wifiguest24_wifiguest5_enable": 0, "guest_access_restrict_enable": 1
	}`), &isolate); err != nil {
		t.Fatal(err)
	}
	if isolate.GuestAccessRestrictEnable == nil || !*isolate.GuestAccessRestrictEnable || isolate.LANWiFiMainEnable == nil || *isolate.LANWiFiMainEnable {
		t.Fatalf("unexpected Wi-Fi isolation: %#v", isolate)
	}

	var config FirewallConfig
	if err := json.Unmarshal([]byte(`{
		"portforward_enable": "1", "macipport_filter_policy": "ACCEPT",
		"dmz_enable": "0", "dmz_ip": "", "nat_enable": "1", "other": "x"
	}`), &config); err != nil {
		t.Fatal(err)
	}
	if config.PortForwardEnable == nil || !*config.PortForwardEnable || config.DMZEnable == nil || *config.DMZEnable || config.Extra["other"] != "x" {
		t.Fatalf("unexpected firewall config: %#v", config)
	}
	var upnp UPnPConfig
	if err := json.Unmarshal([]byte(`{"enabled":"1","enable_upnp":"0"}`), &upnp); err != nil {
		t.Fatal(err)
	}
	if upnp.IsOn() {
		t.Fatal("UPnP must require both enabled flags")
	}

	var filter PortFilterRule
	if err := json.Unmarshal([]byte(`{
		"name":"c", "src_mac":["AA:BB:CC:DD:EE:FF"], "dest_ip":"1.2.3.4",
		"proto":["tcp"], "target":"DROP", "family":"ipv4"
	}`), &filter); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(filter.SrcMAC, []string{"AA:BB:CC:DD:EE:FF"}) || !reflect.DeepEqual(filter.DestIP, []string{"1.2.3.4"}) || len(filter.SrcIP) != 0 {
		t.Fatalf("unexpected filter lists: %#v", filter)
	}

	var domain DomainFilterRule
	if err := json.Unmarshal([]byte(`{"fqdn":"example.com","target":"DROP","enable":"1"}`), &domain); err != nil {
		t.Fatal(err)
	}
	if !domain.IsURLFilter() {
		t.Fatal("plain DROP domain should be a URL filter")
	}
	if err := json.Unmarshal([]byte(`{"fqdn":"example.com","target":"DROP","mac":"AA:BB:CC:DD:EE:FF"}`), &domain); err != nil {
		t.Fatal(err)
	}
	if domain.IsURLFilter() {
		t.Fatal("per-device domain must not be a URL filter")
	}
	if ProtocolBoth.wire() != "tcp udp" || flqdPortRange(nil) != "1-65535" || flqdPortRange(&PortRange{Start: 80, End: 80}) != "80-80" {
		t.Fatal("protocol or port-range conversion changed")
	}
	empty := ""
	if flqdOptionalNonEmpty(&empty) != nil {
		t.Fatal("empty optional address must be omitted")
	}

	encoded := flqdMarshalCommand(t, config)
	flqdAssertJSON(t, encoded, []byte(`{
		"portforward_enable":true,"portmapping_enable":null,"macipport_filter_enable":null,
		"macipport_filter_policy":"ACCEPT","nat_enable":true,"dmz_enable":false,"dmz_ip":"",
		"remote_web_access_enable":null,"wan_ping_enable":null,"other":"x"
	}`))
}

func TestFirewallCommandRustSamples(t *testing.T) {
	srcPort, destPort, destIP := "1-65535", "443-443", "1.2.3.4"
	tests := []struct {
		name    string
		command UbusCommand
		method  string
		json    string
	}{
		{"add forward", &RouterAddPortForwardCommand{Action: "add", DestIP: "192.168.0.5", SrcDPort: "80-81", Proto: "tcp udp", Comment: "web", Enabled: 1}, "router_set_portforward", `{"action":"add","dest_ip":"192.168.0.5","src_dport":"80-81","proto":"tcp udp","comment":"web","enabled":1}`},
		{"delete forwards", &RouterDeletePortForwardsCommand{Action: "delete", SectionID: []string{"cfg1", "cfg2"}}, "router_set_portforward", `{"action":"delete","section_id":["cfg1","cfg2"]}`},
		{"forward switch", &RouterSetPortForwardSwitchCommand{PortForwardEnable: 1}, "router_set_portforward_switch", `{"portforward_enable":1}`},
		{"add mapping", &RouterAddPortMappingCommand{Action: "add", SrcDPort: "8080-8080", DestPort: "80-80", DestIP: "192.168.0.5", Proto: "tcp", Comment: "", Enabled: 1}, "router_set_portmapping", `{"action":"add","src_dport":"8080-8080","dest_port":"80-80","dest_ip":"192.168.0.5","proto":"tcp","comment":"","enabled":1}`},
		{"delete mapping", &RouterDeletePortMappingsCommand{Action: "delete", SectionID: []string{"cfg1"}}, "router_set_portmapping", `{"action":"delete","section_id":["cfg1"]}`},
		{"mapping switch", &RouterSetPortMappingSwitchCommand{PortMappingEnable: 0}, "router_set_portmapping_switch", `{"portmapping_enable":0}`},
		{"add filter", &RouterAddMACIPPortFilterCommand{Action: "add", Comment: "c", Proto: "tcp", SrcPort: &srcPort, DestPort: &destPort, Src: "lan", Dest: "wan", DestIP: &destIP, Target: "DROP", Family: "ipv4", Enabled: 1}, "router_set_macipport_filter", `{"action":"add","comment":"c","proto":"tcp","src_port":"1-65535","dest_port":"443-443","src":"lan","dest":"wan","dest_ip":"1.2.3.4","target":"DROP","family":"ipv4","enabled":1}`},
		{"delete filter", &RouterDeleteMACIPPortFiltersCommand{Action: "delete", SectionID: []string{}}, "router_set_macipport_filter", `{"action":"delete","section_id":[]}`},
		{"filter switch", &RouterSetMACIPPortFilterSwitchCommand{MACIPPortFilterEnable: 1, DefaultFirewallPolicy: "ACCEPT"}, "router_set_macipport_filter_switch", `{"macipport_filter_enable":1,"default_firewall_policy":"ACCEPT"}`},
		{"add domain", &RouterAddDomainFilterCommand{Action: "add", Enable: 1, Target: "DROP", FQDN: "example.com"}, "router_set_domain_filter", `{"action":"add","enable":1,"target":"DROP","fqdn":"example.com"}`},
		{"delete domain", &RouterDeleteDomainFiltersCommand{Action: "delete", SectionID: []string{"cfg1"}}, "router_set_domain_filter", `{"action":"delete","section_id":["cfg1"]}`},
		{"NAT", &RouterSetNATSwitchCommand{Enable: 1}, "router_set_nat_switch", `{"enable":1}`},
		{"ALG", &RouterSetALGSwitchCommand{ALGSIPEnable: 0}, "router_set_alg_switch", `{"alg_sip_enable":0}`},
		{"remote ACL", &RouterSetRemoteACLCommand{IsTest: false, RemoteWebAccessEnable: 0, WANPingEnable: 1}, "router_set_remote_acl", `{"isTest":false,"remote_web_access_enable":0,"wan_ping_enable":1}`},
		{"get isolate", &RouterGetWiFiIsolateCommand{}, "router_get_wifi_isolate", `{}`},
		{"set isolate", &RouterSetWiFiIsolateCommand{GuestAccessRestrictEnable: 1}, "router_set_wifi_isolate", `{"guest_access_restrict_enable":1}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.command.Module() != "zwrt_router.api" || test.command.Method() != test.method || !test.command.Authenticated() {
				t.Fatalf("unexpected command identity: %T", test.command)
			}
			flqdAssertJSON(t, flqdMarshalCommand(t, test.command), []byte(test.json))
		})
	}
}

func TestFirewallHighLevelPayloadsAndUCI(t *testing.T) {
	client, mock := newFlqdTestRouter(t, func(call flqdTestCall) any {
		if call.Method == "get" {
			var args map[string]any
			_ = json.Unmarshal(call.Args, &args)
			if args["type"] == "redirect" {
				return map[string]any{"values": map[string]any{
					"cfg2": map[string]any{".name": "cfg2", ".index": 2, "src": "portforward", "target": ""},
					"cfg1": map[string]any{".name": "cfg1", ".index": 1, "name": "web", "src": "portforward", "dest_ip": "192.168.0.5", "src_dport": "80-81", "proto": []string{"tcp", "udp"}, "target": "DNAT"},
				}}
			}
		}
		return map[string]any{}
	})
	ctx := context.Background()
	forward := &PortForward{IPAddress: "192.168.0.5", PortStart: 80, PortEnd: 81, Protocol: ProtocolBoth, Comment: "web"}
	if err := client.FirewallAddPortForward(ctx, forward); err != nil {
		t.Fatal(err)
	}
	empty := ""
	filter := &PortFilter{Family: IPFamilyIPv4, Protocol: FilterProtocolTCP, SrcIP: &empty, DestIP: flqdStringPointer("1.2.3.4"), DestPorts: &PortRange{Start: 443, End: 443}, Comment: "c"}
	if err := client.FirewallAddPortFilter(ctx, filter); err != nil {
		t.Fatal(err)
	}
	if err := client.FirewallSetRemoteAccess(ctx, false, true); err != nil {
		t.Fatal(err)
	}
	if err := client.FirewallDeletePortFilters(ctx, nil); err != nil {
		t.Fatal(err)
	}
	rules, err := client.FirewallPortForwards(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || rules[0].Section != "cfg1" || !reflect.DeepEqual(rules[0].Proto, []string{"tcp", "udp"}) {
		t.Fatalf("unexpected redirects: %#v", rules)
	}
	invalid := *forward
	invalid.PortStart, invalid.PortEnd = 90, 80
	if err := client.FirewallAddPortForward(ctx, &invalid); err == nil {
		t.Fatal("reversed port range should fail locally")
	}
	calls := mock.Calls()
	if len(calls) != 5 {
		t.Fatalf("got %d calls, want 5 (invalid input must not write)", len(calls))
	}
	flqdAssertCall(t, calls[0], "zwrt_router.api", "router_set_portforward", `{"action":"add","dest_ip":"192.168.0.5","src_dport":"80-81","proto":"tcp udp","comment":"web","enabled":1}`)
	flqdAssertCall(t, calls[1], "zwrt_router.api", "router_set_macipport_filter", `{"action":"add","comment":"c","proto":"tcp","src_port":"1-65535","dest_port":"443-443","src":"lan","dest":"wan","dest_ip":"1.2.3.4","target":"DROP","family":"ipv4","enabled":1}`)
	flqdAssertCall(t, calls[2], "zwrt_router.api", "router_set_remote_acl", `{"isTest":false,"remote_web_access_enable":0,"wan_ping_enable":1}`)
	flqdAssertCall(t, calls[3], "zwrt_router.api", "router_set_macipport_filter", `{"action":"delete","section_id":[]}`)
	flqdAssertCall(t, calls[4], "uci", "get", `{"config":"firewall","type":"redirect","match":{"src":"portforward"}}`)
}

func TestFirewallDMZAndUPnPPayloads(t *testing.T) {
	client, mock := newFlqdTestRouter(t, nil)
	ctx := context.Background()
	if err := client.FirewallSetDMZ(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := client.FirewallSetUPnP(ctx, false); err != nil {
		t.Fatal(err)
	}
	calls := mock.Calls()
	flqdAssertCall(t, calls[0], "zwrt_router.api", "router_set_dmz", `{"dmz_enable":0}`)
	flqdAssertCall(t, calls[1], "zwrt_router.api", "router_set_upnp_switch", `{"enable_upnp":0}`)
}
