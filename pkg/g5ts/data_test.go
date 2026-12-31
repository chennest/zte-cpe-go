package g5ts

import (
	"context"
	"encoding/json"
	"testing"
)

func TestWWANInterfaceRustSample(t *testing.T) {
	var iface WWANInterface
	if err := json.Unmarshal([]byte(`{
		"cid":1,"connect_mode":1,"enable":0,"roam_enable":0,
		"roll_connect_status":"init","connect_status":"ipv4_ipv6_connected",
		"connect_fail_count":0,"ipv4_dev_name":"wan1","ipv4_address":"10.0.0.2",
		"ipv4_gateway":"10.0.0.1","ipv4_netmask":"255.0.0.0",
		"ipv4_dns_prefer":"10.0.0.53","ipv4_dns_standby":"10.0.0.54",
		"ipv6_address":"2001:db8::2","ipv6_dns_prefer":"2001:db8::53"
	}`), &iface); err != nil {
		t.Fatal(err)
	}
	if iface.ConnectMode == nil || *iface.ConnectMode != 1 || iface.Enable == nil || *iface.Enable {
		t.Fatalf("WWAN flags = %+v", iface)
	}
	if iface.ConnectStatus == nil || *iface.ConnectStatus != "ipv4_ipv6_connected" ||
		iface.IPv6DNSPreferred == nil || *iface.IPv6DNSPreferred != "2001:db8::53" {
		t.Fatalf("WWAN addresses = %+v", iface)
	}
}

func TestTrafficStatsRustSample(t *testing.T) {
	var stats TrafficStats
	if err := json.Unmarshal([]byte(`{
		"cid":1,"month_time":534070,"month_tx_bytes":1449855266,
		"month_rx_bytes":2009241050,"month_tx_packets":4551400,
		"month_rx_packets":10624937,"month_tx_drop_packets":115,
		"month_rx_drop_packets":115,"month_tx_error_packets":0,"month_rx_error_packets":1
	}`), &stats); err != nil {
		t.Fatal(err)
	}
	if stats.MonthTime == nil || *stats.MonthTime != 534070 || stats.MonthTotalBytes() != 3459096316 ||
		stats.MonthRxErrorPackets == nil || *stats.MonthRxErrorPackets != 1 {
		t.Fatalf("traffic stats = %+v, total %d", stats, stats.MonthTotalBytes())
	}
	if err := json.Unmarshal([]byte(`{"month_tx_bytes":"","month_rx_bytes":"12"}`), &stats); err != nil {
		t.Fatal(err)
	}
	if stats.MonthTxBytes != nil || stats.MonthTotalBytes() != 12 {
		t.Fatalf("lenient traffic stats = %+v", stats)
	}
}

func TestTrafficLimitRustSamples(t *testing.T) {
	var raw RawTrafficLimit
	if err := json.Unmarshal([]byte(`{"cid":1,"enable":0,"type":2,"value":"0","ratio":0,"overflow":0}`), &raw); err != nil {
		t.Fatal(err)
	}
	limit := raw.TrafficLimit()
	if limit.Enabled || limit.LimitType != TrafficLimitData || raw.Overflow == nil || *raw.Overflow {
		t.Fatalf("disabled traffic limit = %+v, raw %+v", limit, raw)
	}
	if raw.LimitType == nil || *raw.LimitType != 2 {
		t.Fatalf("raw type field = %v", raw.LimitType)
	}
	if err := json.Unmarshal([]byte(`{"enable":"1","type":"1","value":"36000","ratio":80}`), &raw); err != nil {
		t.Fatal(err)
	}
	limit = raw.TrafficLimit()
	if !limit.Enabled || limit.LimitType != TrafficLimitTime || limit.Value != 36000 || limit.AlertPercent != 80 {
		t.Fatalf("enabled traffic limit = %+v", limit)
	}
}

func TestTrafficClearDayRustSample(t *testing.T) {
	var clearDay TrafficClearDay
	if err := json.Unmarshal([]byte(`{"cid":1,"enable":1,"clearday":1}`), &clearDay); err != nil {
		t.Fatal(err)
	}
	if clearDay.Enable == nil || !*clearDay.Enable || clearDay.ClearDay == nil || *clearDay.ClearDay != 1 {
		t.Fatalf("clear day = %+v", clearDay)
	}
}

func TestDataCommandWireFormat(t *testing.T) {
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_data", Method: "get_wwaniface", Args: map[string]any{"source_module": "web", "cid": 1}, Result: map[string]any{"cid": 1, "enable": 1}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "set_wwaniface", Args: map[string]any{
			"source_module": "web", "cid": 1, "connect_mode": 1, "roam_enable": 0,
		}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "set_wwaniface", Args: map[string]any{"source_module": "web", "cid": 1, "enable": 1}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "get_wwandst", Args: map[string]any{"source_module": "web", "cid": 1, "type": 2}, Result: map[string]any{"month_tx_bytes": "5", "month_rx_bytes": "7"}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "get_wwandst", Args: map[string]any{"source_module": "web", "cid": 1, "type": 1}, Result: map[string]any{"month_time": "60"}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "get_wwandst_monthlimit", Args: map[string]any{"source_module": "web", "cid": 1}, Result: map[string]any{"enable": 1, "type": 2, "value": "1000", "ratio": 90}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "set_wwandst_monthlimit", Args: map[string]any{
			"source_module": "web", "cid": 1, "enable": 1, "type": 2, "value": "1000", "ratio": 90,
		}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "set_wwandst_monthlimit", Args: map[string]any{"source_module": "web", "cid": 1, "enable": 0}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "get_wwandst_clearday", Args: map[string]any{"source_module": "web", "cid": 1}, Result: map[string]any{"enable": 1, "clearday": 15}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "set_wwandst_clearday", Args: map[string]any{
			"source_module": "web", "cid": 1, "enable": 1, "clearday": 15,
		}},
		ndssExpectedRPC{Module: "zwrt_data", Method: "set_wwandst_calibmonth", Args: map[string]any{
			"source_module": "web", "cid": 1, "type": 2, "value": "5",
		}},
	)
	ctx := context.Background()
	if _, err := client.WWANInterface(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.SetWWANInterface(ctx, WWANInterfaceSettings{AutoConnect: ndssPtr(true), Roaming: ndssPtr(false)}); err != nil {
		t.Fatal(err)
	}
	if err := client.SetWWANInterface(ctx, WWANInterfaceSettings{Enable: ndssPtr(true)}); err != nil {
		t.Fatal(err)
	}
	stats, err := client.TrafficStats(ctx)
	if err != nil || stats.MonthTotalBytes() != 12 {
		t.Fatalf("TrafficStats = %+v, %v", stats, err)
	}
	if _, err := client.TrafficStatsOfType(ctx, 1); err != nil {
		t.Fatal(err)
	}
	raw, err := client.RawTrafficLimit(ctx)
	if err != nil || raw.TrafficLimit().Value != 1000 {
		t.Fatalf("RawTrafficLimit = %+v, %v", raw, err)
	}
	if err := client.SetTrafficLimit(ctx, TrafficLimit{Enabled: true, LimitType: TrafficLimitData, Value: 1000, AlertPercent: 90}); err != nil {
		t.Fatal(err)
	}
	if err := client.SetTrafficLimit(ctx, TrafficLimit{}); err != nil {
		t.Fatal(err)
	}
	clearDay, err := client.TrafficClearDay(ctx)
	if err != nil || clearDay.ClearDay == nil || *clearDay.ClearDay != 15 {
		t.Fatalf("TrafficClearDay = %+v, %v", clearDay, err)
	}
	if err := client.SetTrafficClearDay(ctx, true, 15); err != nil {
		t.Fatal(err)
	}
	if err := client.CalibrateTraffic(ctx, TrafficLimitData, 5); err != nil {
		t.Fatal(err)
	}
}

func TestDataValidationDoesNotCallRouter(t *testing.T) {
	client := ndssNewTestClient(t)
	ctx := context.Background()
	for _, percent := range []int32{0, 101} {
		if err := client.SetTrafficLimit(ctx, TrafficLimit{Enabled: true, AlertPercent: percent}); err == nil {
			t.Errorf("alert percent %d accepted", percent)
		}
	}
	for _, day := range []uint8{0, 32} {
		if err := client.SetTrafficClearDay(ctx, true, day); err == nil {
			t.Errorf("clear day %d accepted", day)
		}
	}
}
