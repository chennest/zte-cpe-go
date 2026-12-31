package g5ts

import (
	"context"
	"encoding/json"
	"testing"
)

func TestVPNConfigDecryptAndLenientParse(t *testing.T) {
	var pptpSecret, l2tpSecret, tunnelSecret, ipsecSecret string
	client, _ := newPortMockClient(t, func(call portRPCCall) any {
		if call.Key() != "zwrt_tunnel.config.get" {
			t.Errorf("unexpected RPC %s", call.Key())
		}
		return map[string]any{
			"cur_type": "pptp",
			"pptp":     map[string]any{"server_address": "", "username": "", "password": pptpSecret, "auto_start": "1", "connect_status": ""},
			"l2tp":     map[string]any{"server_address": "", "username": "", "password": l2tpSecret, "tunnel_password": tunnelSecret, "auto_start": 1, "hostname": "host"},
			"gre":      map[string]any{"auto_start": "1", "level": "", "host": ""},
			"ipsec":    map[string]any{"password": ipsecSecret, "show_adv": "", "auto_start": "1"},
			"vxlan":    map[string]any{"auto_start": "1"},
		}
	})
	var err error
	for target, plain := range map[*string]string{&pptpSecret: "p1", &l2tpSecret: "p2", &tunnelSecret: "p3", &ipsecSecret: "p4"} {
		value, encryptErr := client.encrypt(plain)
		if encryptErr != nil {
			t.Fatal(encryptErr)
		}
		*target = value
	}
	config, err := client.VPNConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if typ, ok := config.CurrentType(); !ok || typ != VPNTypePPTP {
		t.Fatalf("current type = %q, %v", typ, ok)
	}
	if status, ok := config.ConnectStatus(); !ok || status != "" {
		t.Fatalf("empty status must be present: %q, %v", status, ok)
	}
	if config.PPTP.Password == nil || *config.PPTP.Password != "p1" || config.L2TP.Password == nil || *config.L2TP.Password != "p2" || config.L2TP.TunnelPassword == nil || *config.L2TP.TunnelPassword != "p3" || config.IPsec.Password == nil || *config.IPsec.Password != "p4" {
		t.Fatalf("passwords not decrypted: %+v", config)
	}
	if config.IPsec.ShowAdv != nil || config.Extra["vxlan"] == nil || config.L2TP.Extra["hostname"] == nil {
		t.Fatalf("optional/extra semantics lost: %+v", config)
	}
	settings, err := NewVPNClientSettingsFromConfig(&config, VPNTypeIPsec)
	if err != nil || settings.IPsec == nil || settings.IPsec.Advanced != nil || !settings.IPsec.AutoStart {
		t.Fatalf("settings = %+v, %v", settings, err)
	}
	settings, err = NewVPNClientSettingsFromConfig(&config, VPNTypeL2TP)
	if err != nil || settings.L2TP == nil || settings.L2TP.Password != "p2" {
		t.Fatalf("L2TP settings = %+v, %v", settings, err)
	}
}

func TestVPNSetClientDisconnectsAndOmitsConditionalFields(t *testing.T) {
	client, mock := newPortMockClient(t, func(call portRPCCall) any {
		switch call.Key() {
		case "zwrt_tunnel.config.get":
			return map[string]any{"cur_type": "pptp", "pptp": map[string]any{"connect_status": "connected"}}
		case "zwrt_tunnel.pptp.handle", "zwrt_tunnel.gre.config.set", "zwrt_tunnel.ipsec.config.set":
			return map[string]any{}
		default:
			t.Errorf("unexpected RPC %s", call.Key())
			return map[string]any{}
		}
	})
	ctx := context.Background()
	gre := VPNClientSettings{GRE: &GRESettings{AutoStart: true, Level: "2", ServerAddress: "198.51.100.1", Host: "10.0.0.1", Remote: "10.0.0.2", RemoteIP: "192.168.50.0", RemoteMask: "255.255.255.0"}}
	if err := client.SetVPNClient(ctx, gre); err != nil {
		t.Fatal(err)
	}
	calls := mock.Calls()
	if len(calls) != 3 || calls[1].Key() != "zwrt_tunnel.pptp.handle" {
		t.Fatalf("disconnect order = %#v", calls)
	}
	assertPortJSON(t, calls[1].Args, `{"action":"disconnect"}`)
	assertPortJSON(t, calls[2].Args, `{"auto_start":"1","level":"2","server_address":"198.51.100.1"}`)
	ipsec := VPNClientSettings{IPsec: &IPsecSettings{AutoStart: false, ServerAddress: "198.51.100.1", Password: "secret", RemoteAddress: "192.168.50.0", RemoteNetmask: "255.255.255.0"}}
	if err := client.SetVPNClient(ctx, ipsec); err != nil {
		t.Fatal(err)
	}
	var request struct {
		AutoStart string  `json:"auto_start"`
		ShowAdv   string  `json:"show_adv"`
		Lifetime  *string `json:"lifetime"`
	}
	if err := json.Unmarshal(mock.Last(t).Args, &request); err != nil {
		t.Fatal(err)
	}
	if request.AutoStart != "0" || request.ShowAdv != "0" || request.Lifetime != nil {
		t.Fatalf("IPsec conditional fields = %+v", request)
	}
	var args map[string]json.RawMessage
	if err := json.Unmarshal(mock.Last(t).Args, &args); err != nil {
		t.Fatal(err)
	}
	if len(args["password"]) == 0 || string(args["password"]) == `"secret"` {
		t.Fatalf("password not encrypted: %s", args["password"])
	}
	if err := client.SetVPNClient(ctx, VPNClientSettings{}); err == nil {
		t.Fatal("invalid VPN union accepted")
	}
}

func TestVPNAdvancedAndLevel3Commands(t *testing.T) {
	command := GREConfigSetCommand{AutoStart: true, Level: "3", ServerAddress: "198.51.100.1", Host: portPtr("10.0.0.1"), Remote: portPtr("10.0.0.2"), RemoteIP: portPtr("192.168.50.0"), RemoteMask: portPtr("255.255.255.0")}
	data, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, data, `{"auto_start":"1","level":"3","server_address":"198.51.100.1","host":"10.0.0.1","remote":"10.0.0.2","remote_ip":"192.168.50.0","remote_mask":"255.255.255.0"}`)
	advanced := IPsecConfigSetCommand{AutoStart: true, ServerAddress: "vpn", Password: "enc", ShowAdv: true, RemoteAddress: "remote", RemoteNetmask: "mask", Lifetime: portPtr("3600"), KeyExchange: portPtr("ikev2"), CipherP1: portPtr("aes"), HashP1: portPtr("sha256"), DHP1: portPtr("modp2048"), CipherP2: portPtr("aes"), HashP2: portPtr("sha256")}
	data, err = json.Marshal(advanced)
	if err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, data, `{"auto_start":"1","server_address":"vpn","password":"enc","show_adv":"1","remote_address":"remote","remote_netmask":"mask","lifetime":"3600","key_exchange":"ikev2","cipher_p1":"aes","hash_p1":"sha256","dh_p1":"modp2048","cipher_p2":"aes","hash_p2":"sha256"}`)
}
