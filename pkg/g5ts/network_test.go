package g5ts

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestNetworkInfoRustSample(t *testing.T) {
	var info NetworkInfo
	err := json.Unmarshal([]byte(`{
		"net_select":"NETWORK_auto","net_select_mode":"","network_type":"ENDC",
		"signalbar":"5","simcard_roam":"Home","wan_active_band":"LTE BAND 3",
		"rmcc":262,"rmnc":1,"network_provider":"Operator","cell_id":12345,
		"lte_pci":300,"wan_active_channel":1300,"nr5g_pci":897,
		"nr5g_action_channel":431070,"nr5g_action_band":"n1","nr5g_bandwidth":"20",
		"lteca":"300,3,3010,1300,20.0;","lock_lte_cell":"","lock_nr_cell":"",
		"lte_band_lock":"0x7a0880800c5","lte_band":"1,3,7,8,20,28,32,38,40,41,42,43",
		"nr5g_nsa_band_lock":"","nr5g_sa_band_lock":"1,3,8,28,41,77,78,7,20,38,40,75",
		"nitz_timezone":"1.0","nr5g_rsrp":-92,"nr5g_rsrq":-11,"nr5g_snr":"16.5",
		"lte_rsrp":-95,"lte_snr":"12.0","rscp":0,"ecio":"","new_field":1
	}`), &info)
	if err != nil {
		t.Fatal(err)
	}
	if info.SignalBar == nil || *info.SignalBar != 5 || info.NR5GSNR == nil || *info.NR5GSNR != 16.5 {
		t.Fatalf("numeric string parsing failed: signal=%v snr=%v", info.SignalBar, info.NR5GSNR)
	}
	if info.LTERSRP == nil || *info.LTERSRP != -95 {
		t.Fatalf("LTE RSRP = %v, want -95", info.LTERSRP)
	}
	if selection, ok := ParseNetworkSelection(*info.NetSelect); !ok || selection != NetworkSelectionAuto {
		t.Fatalf("network selection = %q, %v", selection, ok)
	}
	if _, ok := info.Extra["new_field"]; !ok {
		t.Error("unknown new_field was not preserved")
	}
	locks := info.BandLocks()
	if !reflect.DeepEqual(locks.LTEBands, LTEBands[:]) {
		t.Fatalf("LTE bands = %v, want %v", locks.LTEBands, LTEBands)
	}
	if len(locks.NRSABands) != 12 || len(locks.NRNSABands) != 0 || locks.NRCell != nil || locks.LTECell != nil {
		t.Fatalf("unexpected locks: %+v", locks)
	}
	if locks.LTEBandMask == nil || *locks.LTEBandMask != "0x7a0880800c5" {
		t.Fatalf("LTE band mask = %v", locks.LTEBandMask)
	}
}

func TestNetworkBandAndCellHelpers(t *testing.T) {
	joined, err := ndssJoinBands([]uint16{1, 3, 78})
	if err != nil || joined != "1,3,78" {
		t.Fatalf("join bands = %q, %v", joined, err)
	}
	if _, err := ndssJoinBands(nil); err == nil {
		t.Error("empty band list was accepted")
	}
	if got := ndssParseBandList(ndssPtr("n1, n78, bad")); !reflect.DeepEqual(got, []uint16{1, 78}) {
		t.Fatalf("parse band list = %v", got)
	}

	info := NetworkInfo{LockNRCell: ndssPtr("897,431070,n1")}
	cell := info.NRCellLock()
	want := NRCellLock{PCI: 897, ARFCN: 431070, Band: 1}
	if cell == nil || *cell != want {
		t.Fatalf("NR cell = %+v, want %+v", cell, want)
	}
	info.LockNRCell = ndssPtr(",,")
	if info.NRCellLock() != nil {
		t.Error("invalid NR cell lock was accepted")
	}
}

func TestParseScanResultsRustSample(t *testing.T) {
	results := ParseScanResults(`2,"Telekom.de",26201,7;1,"vodafone","26202",12;3,"o2",26203,0;`)
	if len(results) != 3 {
		t.Fatalf("scan result count = %d, want 3", len(results))
	}
	want := ScannedNetwork{State: 2, ShortName: "Telekom.de", Numeric: "26201", RAT: 7}
	if results[0] != want || results[1].Numeric != "26202" || results[1].RAT != 12 {
		t.Fatalf("scan results = %+v", results)
	}
	if got := ParseScanResults(""); len(got) != 0 {
		t.Fatalf("empty scan results = %+v", got)
	}
}

func TestNetworkProgressAndAntennaRustSamples(t *testing.T) {
	var progress SignalDetectProgress
	if err := json.Unmarshal([]byte(`{"progress":"","quality":""}`), &progress); err != nil {
		t.Fatal(err)
	}
	if progress.Done() || progress.Progress != nil || progress.Quality != nil {
		t.Fatalf("empty progress parsed as %+v", progress)
	}
	if err := json.Unmarshal([]byte(`{"progress":"4","quality":"3"}`), &progress); err != nil {
		t.Fatal(err)
	}
	if !progress.Done() || progress.Quality == nil || *progress.Quality != 3 {
		t.Fatalf("done progress parsed as %+v", progress)
	}

	var state AntennaState
	if err := json.Unmarshal([]byte(`{"ant_state":"internal","ant_ext_to_inter_flag":""}`), &state); err != nil {
		t.Fatal(err)
	}
	if state.AntState == nil || *state.AntState != "internal" {
		t.Fatalf("antenna state = %+v", state)
	}
	var rsrp AntennaRSRP
	if err := json.Unmarshal([]byte(`{"int_rsrp0":"-83","int_rsrp1":"-75","ext_rsrp0":"-82","ext_rsrp1":"-75"}`), &rsrp); err != nil {
		t.Fatal(err)
	}
	if rsrp.IntRSRP0 == nil || *rsrp.IntRSRP0 != -83 || !rsrp.ExternalUsable() {
		t.Fatalf("usable antenna RSRP = %+v", rsrp)
	}
	if err := json.Unmarshal([]byte(`{"ext_rsrp0":"-140","ext_rsrp1":"-75"}`), &rsrp); err != nil {
		t.Fatal(err)
	}
	if rsrp.ExternalUsable() {
		t.Error("RSRP -140 must count as no signal")
	}
	if err := json.Unmarshal([]byte(`{"ext_rsrp0":"","ext_rsrp1":"-75"}`), &rsrp); err != nil {
		t.Fatal(err)
	}
	if rsrp.ExternalUsable() {
		t.Error("missing RSRP must count as no signal")
	}
}

func TestNetworkCommandWireFormat(t *testing.T) {
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_set_netselect", Args: map[string]any{"net_select": "Only_5G"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_lock_nr_cell", Args: map[string]any{
			"lock_nr_pci": "897", "lock_nr_earfcn": "431070", "lock_nr_cell_band": "1",
		}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_set_sa_bandlock", Args: map[string]any{"nr5g_sa_band_lock": "1,78"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_set_sa_bandlock", Args: map[string]any{"nr5g_band": "3,78", "nr5g_type": "1"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_set_lte_ext_band", Args: map[string]any{"lte_band": "1,7"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_reset_band_cell_setting", Args: map[string]any{}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_set_external_ant", Args: map[string]any{"ant_ext_inter_state": "internal"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_add_item_signal_quality", Args: map[string]any{
			"location": "Kitchen", "quality": "3", "date": "1760000000000",
		}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_modify_item_signal_quality", Args: map[string]any{
			"section_id": []string{"cfg01"}, "location": "Attic",
		}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_delete_item_signal_quality", Args: map[string]any{"section_id": []string{"cfg01"}}},
	)
	ctx := context.Background()
	if err := client.SetNetworkSelection(ctx, NetworkSelectionOnlyNR); err != nil {
		t.Fatal(err)
	}
	if err := client.LockNRCell(ctx, NRCellLock{PCI: 897, ARFCN: 431070, Band: 1}); err != nil {
		t.Fatal(err)
	}
	if err := client.SetNRSABands(ctx, []uint16{1, 78}); err != nil {
		t.Fatal(err)
	}
	if err := client.SetNRNSABands(ctx, []uint16{3, 78}); err != nil {
		t.Fatal(err)
	}
	if err := client.LockLTEBands(ctx, []uint16{7, 1, 7}); err != nil {
		t.Fatal(err)
	}
	if err := client.ResetBandCellLocks(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.SetAntenna(ctx, AntennaInternal); err != nil {
		t.Fatal(err)
	}
	if err := client.AddSignalQualityRecord(ctx, "Kitchen", 3, 1760000000000); err != nil {
		t.Fatal(err)
	}
	if err := client.RenameSignalQualityRecord(ctx, "cfg01", "Attic"); err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteSignalQualityRecord(ctx, "cfg01"); err != nil {
		t.Fatal(err)
	}
}

func ndssFastNetworkTests(t *testing.T) {
	t.Helper()
	oldPoll, oldScan, oldRegister, oldSettle := ndssNetworkPollInterval, ndssNetworkScanTimeout, ndssNetworkRegTimeout, ndssAntennaSettle
	ndssNetworkPollInterval = 0
	ndssNetworkScanTimeout = time.Second
	ndssNetworkRegTimeout = time.Second
	ndssAntennaSettle = 0
	t.Cleanup(func() {
		ndssNetworkPollInterval, ndssNetworkScanTimeout, ndssNetworkRegTimeout, ndssAntennaSettle = oldPoll, oldScan, oldRegister, oldSettle
	})
}

func TestNetworkScanRegisterAndSignalDetection(t *testing.T) {
	ndssFastNetworkTests(t)
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_manual_scan", Args: map[string]any{}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_m_netselect_status", Args: map[string]any{}, Result: map[string]any{"m_netselect_status": "manual_selecting"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_m_netselect_status", Args: map[string]any{}, Result: map[string]any{"m_netselect_status": "manual_success"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_m_netselect_contents", Args: map[string]any{}, Result: map[string]any{"m_netselect_contents": `2,"Telekom.de",26201,7;`}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_manual_register", Args: map[string]any{"m_mcc_mnc": "26201", "m_rat": "7"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_m_netselect_result", Args: map[string]any{}, Result: map[string]any{"m_netselect_result": "pending"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_m_netselect_result", Args: map[string]any{}, Result: map[string]any{"m_netselect_result": "manual_success"}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_start_detect_signal_quality", Args: map[string]any{}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_get_progress_and_quality", Args: map[string]any{}, Result: map[string]any{"progress": "3", "quality": ""}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_get_progress_and_quality", Args: map[string]any{}, Result: map[string]any{"progress": "4", "quality": "3"}},
	)
	ctx := context.Background()
	results, err := client.ScanNetworks(ctx)
	if err != nil || len(results) != 1 || results[0].Numeric != "26201" {
		t.Fatalf("ScanNetworks = %+v, %v", results, err)
	}
	if err := client.RegisterNetwork(ctx, "26201", 7); err != nil {
		t.Fatal(err)
	}
	quality, err := client.DetectSignalQuality(ctx)
	if err != nil || quality != 3 {
		t.Fatalf("DetectSignalQuality = %d, %v", quality, err)
	}
}

func TestNetworkRecordsAndAntennaFallback(t *testing.T) {
	ndssFastNetworkTests(t)
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "uci", Method: "get", Args: map[string]any{"config": "zte_nwinfo", "type": "detect_quality_recorder"}, Result: map[string]any{
			"values": map[string]any{
				"cfg02": map[string]any{".type": "detect_quality_recorder", "location": "Attic", "quality": "4", "date": "1760000001000"},
				"cfg01": map[string]any{".type": "detect_quality_recorder", "location": "Kitchen", "quality": "2", "date": "1760000000000"},
			},
		}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_set_external_ant", Args: map[string]any{"ant_ext_inter_state": "external"}},
		ndssExpectedRPC{Module: "uci", Method: "get", Args: map[string]any{"config": "zte_nwinfo", "section": "ant_ext_int_ant_rsrp"}, Result: map[string]any{
			"values": map[string]any{"ext_rsrp0": "-140", "ext_rsrp1": "-75"},
		}},
		ndssExpectedRPC{Module: "zte_nwinfo_api", Method: "nwinfo_set_external_ant", Args: map[string]any{"ant_ext_inter_state": "internal"}},
	)
	records, err := client.SignalQualityRecords(context.Background())
	if err != nil || len(records) != 2 || records[0].ID != "cfg01" || records[1].Location != "Attic" {
		t.Fatalf("SignalQualityRecords = %+v, %v", records, err)
	}
	rsrp, err := client.UseExternalAntenna(context.Background())
	if err == nil || !strings.Contains(err.Error(), "switched back to internal") || rsrp.ExtRSRP0 == nil {
		t.Fatalf("UseExternalAntenna = %+v, %v", rsrp, err)
	}
}

func TestNetworkValidationDoesNotCallRouter(t *testing.T) {
	client := ndssNewTestClient(t)
	ctx := context.Background()
	if err := client.SetLTEBands(ctx, nil); err == nil {
		t.Error("empty LTE band list accepted")
	}
	if err := client.RegisterNetwork(ctx, "", 7); err == nil {
		t.Error("empty operator accepted")
	}
	if err := client.RegisterNetwork(ctx, "26201", 1); err == nil {
		t.Error("invalid RAT accepted")
	}
	if err := client.AddSignalQualityRecord(ctx, "bad($)location", 2, 1); err == nil {
		t.Error("invalid location accepted")
	}
	if err := client.SetNetworkSelection(ctx, NetworkSelection("invalid")); err == nil {
		t.Error("invalid network selection accepted")
	}
}
