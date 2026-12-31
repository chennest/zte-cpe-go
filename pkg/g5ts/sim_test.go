package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestSimInfoRustSample(t *testing.T) {
	var info SimInfo
	if err := json.Unmarshal([]byte(`{
		"pin_status":"0","pinnumber":"3","puknumber":"10","pin_puk_at_wait":"",
		"sim_states":"sim ready","sim_iccid":"89490000000000000000","sim_gid1":"1",
		"sim_imsi":"ENCRYPTED==","msisdn":"ENCRYPTED==","mdm_mcc":"262","mdm_mnc":"01",
		"spn_name_data":"004F0070","spn_b1_flag":"0","spn_b2_flag":"0",
		"modem_main_state":"modem_init_complete","wlan_mac_address":"00:11:22:33:44:55",
		"current_sim_slot":"1","seecom_card_flag":"0"
	}`), &info); err != nil {
		t.Fatal(err)
	}
	if info.PINStatus == nil || *info.PINStatus || info.PINNumber == nil || *info.PINNumber != 3 ||
		info.PUKNumber == nil || *info.PUKNumber != 10 {
		t.Fatalf("SIM status = %+v", info)
	}
	if spn, ok := info.SPN(); !ok || spn != "Op" {
		t.Fatalf("SPN = %q, %v", spn, ok)
	}
	if info.WaitingForPIN() || info.WaitingForPUK() {
		t.Error("ready SIM reported as waiting for a code")
	}
	if _, ok := info.Extra["seecom_card_flag"]; !ok {
		t.Error("unknown SIM field was not preserved")
	}
}

func TestSIMLockTrialsAndDeviceInfoRustSamples(t *testing.T) {
	var trials SIMLockTrials
	if err := json.Unmarshal([]byte(`{"ret":-1,"available_trials":""}`), &trials); err != nil {
		t.Fatal(err)
	}
	if trials.Remaining() != 0 {
		t.Fatalf("unknown trials = %d", trials.Remaining())
	}
	if err := json.Unmarshal([]byte(`{"ret":0,"available_trials":"5"}`), &trials); err != nil {
		t.Fatal(err)
	}
	if trials.Remaining() != 5 {
		t.Fatalf("remaining trials = %d", trials.Remaining())
	}

	var info ModemDeviceInfo
	if err := json.Unmarshal([]byte(`{
		"imei":"000000000000000","model_name":"G5TS","hardware_verson":"HW1",
		"wlan_mac_address":"00:11:22:33:44:55",".name":"device_info"
	}`), &info); err != nil {
		t.Fatal(err)
	}
	if info.HardwareVersion == nil || *info.HardwareVersion != "HW1" || info.ModelName == nil || *info.ModelName != "G5TS" {
		t.Fatalf("modem info = %+v", info)
	}
	if _, ok := info.Extra[".name"]; !ok {
		t.Error("UCI .name not preserved in Extra")
	}
}

func TestSimInfoDecryptsIdentity(t *testing.T) {
	client := ndssNewTestClient(t, ndssExpectedRPC{
		Module: "zwrt_zte_mdm.api", Method: "get_sim_info", Args: map[string]any{},
		Result: map[string]any{
			"sim_imsi": ndssTestEncrypted(t, "262011234567890"), "msisdn": ndssTestEncrypted(t, "+491701234567"),
			"modem_main_state": "modem_init_complete",
		},
	})
	info, err := client.SimInfo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.SIMIMSI == nil || *info.SIMIMSI != "262011234567890" || info.MSISDN == nil || *info.MSISDN != "+491701234567" {
		t.Fatalf("decrypted identity = %+v", info)
	}
}

func TestSIMPINPUKCommandWireFormat(t *testing.T) {
	var client *G5tsClient
	client = ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "sim_verify_pin_puk", Check: func(args map[string]any) error {
			if args["puk_num"] != "" {
				return fmt.Errorf("PIN request puk_num = %v, want empty", args["puk_num"])
			}
			return ndssCheckDecrypted(t, client, args, "pin_num", "1234")
		}},
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "sim_verify_pin_puk", Check: func(args map[string]any) error {
			if err := ndssCheckDecrypted(t, client, args, "puk_num", "12345678"); err != nil {
				return err
			}
			return ndssCheckDecrypted(t, client, args, "pin_num", "5678")
		}},
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "sim_change_pin", Check: func(args map[string]any) error {
			if err := ndssCheckDecrypted(t, client, args, "pin_num", "5678"); err != nil {
				return err
			}
			return ndssCheckDecrypted(t, client, args, "new_pin_num", "9012")
		}},
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "sim_change_pin_mode", Check: func(args map[string]any) error {
			if args["pin_mode"].(json.Number).String() != "1" {
				return fmt.Errorf("pin_mode = %v, want 1", args["pin_mode"])
			}
			return ndssCheckDecrypted(t, client, args, "pin_num_m", "9012")
		}},
	)
	ctx := context.Background()
	if err := client.EnterSIMPIN(ctx, "1234"); err != nil {
		t.Fatal(err)
	}
	if err := client.EnterSIMPUK(ctx, "12345678", "5678"); err != nil {
		t.Fatal(err)
	}
	if err := client.ChangeSIMPIN(ctx, "5678", "9012"); err != nil {
		t.Fatal(err)
	}
	if err := client.SetSIMPINRequired(ctx, true, "9012"); err != nil {
		t.Fatal(err)
	}
}

func TestSIMUnlockAndModemInfo(t *testing.T) {
	oldInterval, oldPolls := ndssSIMLockPollInterval, ndssSIMLockPolls
	ndssSIMLockPollInterval = 0
	ndssSIMLockPolls = 20
	t.Cleanup(func() { ndssSIMLockPollInterval, ndssSIMLockPolls = oldInterval, oldPolls })

	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "get_simlock_available_trials", Args: map[string]any{}, Result: map[string]any{"ret": 0, "available_trials": "5"}},
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "set_simlock_nck", Args: map[string]any{"nck": "12345678"}, Result: map[string]any{"ret": "0"}},
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "get_sim_info", Args: map[string]any{}, Result: map[string]any{"modem_main_state": "modem_imsi_waitnck"}},
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "get_sim_info", Args: map[string]any{}, Result: map[string]any{"modem_main_state": "modem_init_complete"}},
		ndssExpectedRPC{Module: "uci", Method: "get", Args: map[string]any{"config": "zwrt_zte_mdm", "section": "device_info"}, Result: map[string]any{
			"values": map[string]any{"imei": "000000000000000", "model_name": "G5TS", "hardware_verson": "HW1"},
		}},
	)
	ctx := context.Background()
	trials, err := client.SIMLockTrials(ctx)
	if err != nil || trials.Remaining() != 5 {
		t.Fatalf("SIMLockTrials = %+v, %v", trials, err)
	}
	if err := client.UnlockSIMLock(ctx, "12345678"); err != nil {
		t.Fatal(err)
	}
	info, err := client.ModemDeviceInfo(ctx)
	if err != nil || info.HardwareVersion == nil || *info.HardwareVersion != "HW1" {
		t.Fatalf("ModemDeviceInfo = %+v, %v", info, err)
	}
}

func TestSIMCodeValidationDoesNotCallRouter(t *testing.T) {
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_zte_mdm.api", Method: "set_simlock_nck", Args: map[string]any{"nck": "12345678"}, Result: map[string]any{"ret": -1}},
	)
	for _, pin := range []string{"", "12a4", "１２３４"} {
		if err := client.EnterSIMPIN(context.Background(), pin); err == nil {
			t.Errorf("invalid PIN %q accepted", pin)
		}
	}
	if err := client.EnterSIMPUK(context.Background(), "12345678", "12a4"); err == nil {
		t.Error("invalid new PIN accepted")
	}
	if err := client.UnlockSIMLock(context.Background(), "12345678"); err == nil {
		t.Error("router-rejected NCK accepted")
	}
}
