package g5ts

import (
	"context"
	"encoding/json"
	"testing"
)

func TestVoIPConfigAndSIPAccount(t *testing.T) {
	var encryptedPassword string
	client, _ := newPortMockClient(t, func(call portRPCCall) any {
		switch call.Key() {
		case "zwrt_voip_api.voip_get_reg_status":
			return map[string]any{"reg_status": "registered"}
		case "zwrt_voip_api.voip_get_sip_account":
			return map[string]any{"display_name": 123, "user_name": "user", "authorized_password": encryptedPassword}
		case "uci.get":
			var args struct {
				Config string `json:"config"`
			}
			if err := json.Unmarshal(call.Args, &args); err != nil {
				t.Error(err)
			}
			if args.Config == "zwrt_voip" {
				return map[string]any{"values": map[string]any{".type": "config", "voip_registration_server": "sip.example.com", "voip_registration_server_port": "5060", "voip_proxy_server": "", "voip_proxy_server_port": "", "voip_outbound_proxy_enable": "1", "voip_outbound_proxy": "out.example.com", "voip_outbound_proxy_port": "5070", "voip_call_waiting_enable": "1", "voip_call_fwd_unconditional_enable": "0", "voip_call_fwd_busy_enable": 1, "voip_call_fwd_busy_number": "123"}}
			}
			return map[string]any{"values": map[string]any{"voice_work_type": "VOIP", "voice_debug_set_voice": 1}}
		default:
			t.Errorf("unexpected RPC %s", call.Key())
			return map[string]any{}
		}
	})
	var err error
	encryptedPassword, err = client.encrypt("sip-secret")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	status, err := client.VoIPRegStatus(ctx)
	if err != nil || status.RegStatus == nil || *status.RegStatus != "registered" {
		t.Fatalf("status = %+v, %v", status, err)
	}
	account, err := client.VoIPSIPAccount(ctx)
	if err != nil || account.DisplayName == nil || *account.DisplayName != "123" || account.AuthorizedPassword == nil || *account.AuthorizedPassword != "sip-secret" {
		t.Fatalf("account = %+v, %v", account, err)
	}
	config, err := client.VoIPConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	server := config.ServerSettings()
	if server.RegistrationServerPort != 5060 || server.ProxyServerPort != 0 || !server.OutboundProxyEnable {
		t.Fatalf("server = %+v", server)
	}
	services := config.SupplementaryService()
	if !services.CallWaiting || !services.ForwardBusy || services.CallHold || services.ForwardBusyNumber != "123" {
		t.Fatalf("services = %+v", services)
	}
	voice, err := client.VoiceConfig(ctx)
	if err != nil || voice.VoiceWorkType == nil || *voice.VoiceWorkType != "VOIP" || voice.DebugVoiceEnabled() == nil || !*voice.DebugVoiceEnabled() {
		t.Fatalf("voice = %+v, %v", voice, err)
	}
}

func TestVoIPSettersPreserveNumericAndOverrideSemantics(t *testing.T) {
	client, mock := newPortMockClient(t, func(call portRPCCall) any { return map[string]any{} })
	ctx := context.Background()
	if err := client.SetVoIPSIPAccount(ctx, "d", "u", "a", "secret"); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"source_module":"web","display_name":"d","user_name":"u","authorized_user_name":"a","authorized_password":`+mustPortEncryptedArg(t, mock.Last(t).Args, "authorized_password")+`}`)
	if err := client.SetVoIPServer(ctx, VoIPServerSettings{RegistrationServer: "reg", RegistrationServerPort: 5060, ProxyServer: "proxy", ProxyServerPort: 5061}); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"source_module":"web","register_server_address":"reg","register_server_port":5060,"proxy_server_address":"proxy","proxy_server_port":5061,"outbound_mode":0}`)
	if err := client.SetVoIPSupplementaryService(ctx, VoIPSupplementaryService{CallWaiting: true, ThreeWayCalling: true, ForwardUnconditional: true, ForwardUnconditionalNumber: "456", ForwardBusy: true, ForwardBusyNumber: "123", ForwardNoAnswer: true, ForwardNoAnswerNumber: "789"}); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"source_module":"web","call_waiting_enable":1,"call_hold_enable":0,"call_conference_enable":1,"call_fwd_unconditional_enable":1,"call_fwd_unconditional_number":"456","call_fwd_busy_enable":0,"call_fwd_busy_number":"123","call_fwd_no_answer_enable":0,"call_fwd_no_answer_number":"789"}`)
	if err := client.SetVoiceWorkType(ctx, "VOIP"); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"voice_work_type":"VOIP","source_module":"web"}`)
	if err := client.SetVoiceDebug(ctx, true); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"debug_set_voice":1}`)
}

func mustPortEncryptedArg(t *testing.T, raw json.RawMessage, name string) string {
	t.Helper()
	var args map[string]json.RawMessage
	if err := json.Unmarshal(raw, &args); err != nil {
		t.Fatal(err)
	}
	if len(args[name]) == 0 {
		t.Fatalf("missing %s in %s", name, raw)
	}
	return string(args[name])
}
