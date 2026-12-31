package exporter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/1zun4/zte-cpe-go/pkg/router"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

type recordedRPC struct {
	module string
	method string
	args   map[string]interface{}
}

type rpcRecorder struct {
	mu    sync.Mutex
	calls []recordedRPC
}

func (r *rpcRecorder) snapshot() []recordedRPC {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]recordedRPC(nil), r.calls...)
}

func newG5TSTestServer(t *testing.T, responses map[string]interface{}, unavailable map[string]bool) (*httptest.Server, *rpcRecorder) {
	t.Helper()
	recorder := &rpcRecorder{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ubus/" {
			t.Errorf("unexpected router request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusNotFound)
			return
		}

		var requests []struct {
			ID     int64         `json:"id"`
			Params []interface{} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&requests); err != nil {
			t.Errorf("decode router request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if len(requests) != 1 || len(requests[0].Params) != 4 {
			t.Errorf("unexpected ubus request: %+v", requests)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		request := requests[0]
		module, moduleOK := request.Params[1].(string)
		method, methodOK := request.Params[2].(string)
		args, argsOK := request.Params[3].(map[string]interface{})
		if !moduleOK || !methodOK || !argsOK {
			t.Errorf("unexpected ubus params: %+v", request.Params)
			http.Error(w, "bad params", http.StatusBadRequest)
			return
		}
		recorder.mu.Lock()
		recorder.calls = append(recorder.calls, recordedRPC{module: module, method: method, args: args})
		recorder.mu.Unlock()

		var result []interface{}
		if unavailable[method] {
			result = []interface{}{4}
		} else {
			response, ok := responses[method]
			if !ok {
				response = map[string]interface{}{}
			}
			result = []interface{}{0, response}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode([]map[string]interface{}{{
			"jsonrpc": "2.0",
			"id":      request.ID,
			"result":  result,
		}}); err != nil {
			t.Errorf("encode router response: %v", err)
		}
	}))
	return server, recorder
}

func newTestExporter(client router.RouterClient, model string) *Exporter {
	exporter := NewExporter(func() (router.RouterClient, error) { return client, nil }, model, "unused")
	// The fake transport does not authenticate; bypass login so the test can
	// assert that collection itself performs read-only RPCs only.
	exporter.client = client
	exporter.logged = true
	return exporter
}

func gatherMetrics(t *testing.T, exporter *Exporter) map[string]*dto.MetricFamily {
	t.Helper()
	registry := prometheus.NewPedanticRegistry()
	if err := registry.Register(exporter); err != nil {
		t.Fatalf("register exporter: %v", err)
	}
	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("gather exporter metrics: %v", err)
	}
	result := make(map[string]*dto.MetricFamily, len(families))
	for _, family := range families {
		result[family.GetName()] = family
	}
	return result
}

func labels(metric *dto.Metric) map[string]string {
	result := make(map[string]string, len(metric.Label))
	for _, pair := range metric.Label {
		result[pair.GetName()] = pair.GetValue()
	}
	return result
}

func findMetric(families map[string]*dto.MetricFamily, name string, wanted map[string]string) (*dto.Metric, bool) {
	family := families[name]
	if family == nil {
		return nil, false
	}
	for _, metric := range family.Metric {
		got := labels(metric)
		matches := true
		for key, value := range wanted {
			if got[key] != value {
				matches = false
				break
			}
		}
		if matches {
			return metric, true
		}
	}
	return nil, false
}

func assertMetric(t *testing.T, families map[string]*dto.MetricFamily, name string, wanted map[string]string, value float64) {
	t.Helper()
	metric, ok := findMetric(families, name, wanted)
	if !ok {
		t.Errorf("metric %s with labels %v not found", name, wanted)
		return
	}
	if got := metric.GetGauge().GetValue(); got != value {
		t.Errorf("metric %s with labels %v = %v, want %v", name, wanted, got, value)
	}
}

func assertMetricLabels(t *testing.T, families map[string]*dto.MetricFamily, name string, wanted map[string]string) {
	t.Helper()
	family := families[name]
	if family == nil || len(family.Metric) != 1 {
		t.Errorf("metric %s should have exactly one sample", name)
		return
	}
	if got := labels(family.Metric[0]); !reflect.DeepEqual(got, wanted) {
		t.Errorf("metric %s labels = %#v, want %#v", name, got, wanted)
	}
}

func TestG5TSTrafficAndCompatibility(t *testing.T) {
	responses := map[string]interface{}{
		"get_sim_info": map[string]interface{}{
			"sim_states": "sim ready",
			"pinnumber":  "2",
			"puknumber":  9,
			"sim_iccid":  "89860012345678901234",
			"mdm_mcc":    "460",
			"mdm_mnc":    "01",
			"sim_imsi":   "",
			"msisdn":     "",
		},
		"nwinfo_get_netinfo": map[string]interface{}{
			"network_type":              "SA",
			"network_provider":          "UNICOM",
			"network_provider_fullname": "China Unicom",
			"rmcc":                      "460",
			"rmnc":                      "01",
			"lac_code":                  10001,
			"nr5g_action_band":          "n78",
			"nr5g_action_channel":       627264,
			"nr5g_cell_id":              123456,
			"nr5g_pci":                  501,
			"nr5g_bandwidth":            "100",
			"nr5g_rssi":                 "-71",
			"lte_rssi":                  "-85",
			"rssi":                      0,
			"nr5g_rsrp":                 "-95",
			"nr5g_rsrq":                 -11,
			"nr5g_snr":                  18,
			"signalbar":                 5,
			"simcard_roam":              "Home",
		},
		"router_get_status": map[string]interface{}{"current_wan_status": "ipv4_ipv6_connected"},
		"get_wwaniface":     map[string]interface{}{"connect_status": ""},
		"get_wwandst": map[string]interface{}{
			"month_time":             "534070",
			"month_tx_bytes":         1449855266,
			"month_rx_bytes":         "2009241050",
			"month_tx_packets":       4551400,
			"month_rx_packets":       10624937,
			"month_tx_drop_packets":  115,
			"month_rx_drop_packets":  "116",
			"month_tx_error_packets": 0,
			"month_rx_error_packets": 1,
		},
		"get_wwandst_monthlimit": map[string]interface{}{
			"enable":                  "1",
			"type":                    "1",
			"value":                   "36000",
			"ratio":                   80,
			"overflow":                "0",
			"flux_limited_disconnect": 1,
		},
		"get_wwandst_clearday": map[string]interface{}{"enable": 1, "clearday": "15"},
	}
	server, recorder := newG5TSTestServer(t, responses, nil)
	defer server.Close()

	client, err := g5ts.New(server.URL)
	if err != nil {
		t.Fatalf("create G5TS client: %v", err)
	}
	exporter := newTestExporter(client, "g5ts")
	exporter.collectOnce()
	families := gatherMetrics(t, exporter)

	assertMetric(t, families, "zte_cpe_scrape_success", nil, 1)
	assertMetric(t, families, "zte_cpe_sim_ready", map[string]string{"model": "g5ts"}, 1)
	assertMetric(t, families, "zte_cpe_sim_pin_remaining", map[string]string{"model": "g5ts"}, 2)
	assertMetric(t, families, "zte_cpe_sim_puk_remaining", map[string]string{"model": "g5ts"}, 9)
	assertMetric(t, families, "zte_cpe_signal_rssi_dbm", map[string]string{"model": "g5ts"}, -71)
	assertMetric(t, families, "zte_cpe_network_connected", map[string]string{"model": "g5ts"}, 1)

	assertMetricLabels(t, families, "zte_cpe_device_info", map[string]string{
		"model": "g5ts", "firmware": "", "hardware_version": "", "imei": "",
		"mac_address": "", "operator": "UNICOM", "network_type": "SA", "iccid": "89860012345678901234",
	})
	assertMetricLabels(t, families, "zte_cpe_network_info", map[string]string{
		"model": "g5ts", "operator": "UNICOM", "operator_fullname": "China Unicom",
		"network_type": "SA", "mcc": "460", "mnc": "01", "lac": "10001",
		"band": "n78", "cell_id": "123456", "pci": "501", "channel": "627264",
		"bandwidth": "100", "roaming": "Home",
	})

	trafficTests := []struct {
		name     string
		labels   map[string]string
		expected float64
	}{
		{"zte_cpe_monthly_traffic_bytes", map[string]string{"model": "g5ts", "direction": "tx"}, 1449855266},
		{"zte_cpe_monthly_traffic_bytes", map[string]string{"model": "g5ts", "direction": "rx"}, 2009241050},
		{"zte_cpe_monthly_traffic_packets", map[string]string{"model": "g5ts", "direction": "tx"}, 4551400},
		{"zte_cpe_monthly_traffic_packets", map[string]string{"model": "g5ts", "direction": "rx"}, 10624937},
		{"zte_cpe_monthly_traffic_dropped_packets", map[string]string{"model": "g5ts", "direction": "tx"}, 115},
		{"zte_cpe_monthly_traffic_dropped_packets", map[string]string{"model": "g5ts", "direction": "rx"}, 116},
		{"zte_cpe_monthly_traffic_error_packets", map[string]string{"model": "g5ts", "direction": "tx"}, 0},
		{"zte_cpe_monthly_traffic_error_packets", map[string]string{"model": "g5ts", "direction": "rx"}, 1},
		{"zte_cpe_monthly_connected_time_seconds", map[string]string{"model": "g5ts"}, 534070},
		{"zte_cpe_monthly_limit_enabled", map[string]string{"model": "g5ts"}, 1},
		{"zte_cpe_monthly_limit_type", map[string]string{"model": "g5ts"}, 1},
		{"zte_cpe_monthly_limit_value", map[string]string{"model": "g5ts", "type": "time"}, 36000},
		{"zte_cpe_monthly_limit_alert_percent", map[string]string{"model": "g5ts"}, 80},
		{"zte_cpe_monthly_limit_overflow", map[string]string{"model": "g5ts"}, 0},
		{"zte_cpe_monthly_limit_disconnect_enabled", map[string]string{"model": "g5ts"}, 1},
		{"zte_cpe_monthly_reset_enabled", map[string]string{"model": "g5ts"}, 1},
		{"zte_cpe_monthly_reset_day", map[string]string{"model": "g5ts"}, 15},
	}
	for _, test := range trafficTests {
		assertMetric(t, families, test.name, test.labels, test.expected)
	}

	calls := recorder.snapshot()
	seenTraffic := false
	for _, call := range calls {
		if strings.HasPrefix(call.method, "set_") {
			t.Errorf("scrape issued configuration RPC %s.%s with args %v", call.module, call.method, call.args)
		}
		if call.method != "get_wwandst" {
			continue
		}
		seenTraffic = true
		if call.module != "zwrt_data" || call.args["source_module"] != "web" || call.args["cid"] != float64(1) || call.args["type"] != float64(2) {
			t.Errorf("monthly traffic RPC = %s.%s %v", call.module, call.method, call.args)
		}
	}
	if !seenTraffic {
		t.Error("monthly traffic RPC was not called")
	}
}

func TestStatusAvailability(t *testing.T) {
	for _, tc := range []struct {
		name           string
		wanUnavailable bool
		want           float64
	}{
		{"only WAN available", false, 1},
		{"all status requests failed", true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, _ := newG5TSTestServer(t, map[string]interface{}{
				"get_wwaniface": map[string]any{"connect_status": "connected"},
			}, map[string]bool{
				"get_sim_info": true, "get": true, "router_get_status": true,
				"get_wwaniface": tc.wanUnavailable,
			})
			defer server.Close()
			client, err := g5ts.New(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			exporter := newTestExporter(client, "g5ts")
			exporter.collectOnce()
			assertMetric(t, gatherMetrics(t, exporter), "zte_cpe_scrape_success", nil, tc.want)
		})
	}
}

func TestG5TSOptionalTrafficEndpoints(t *testing.T) {
	responses := map[string]interface{}{
		"get_wwandst": map[string]interface{}{"month_tx_bytes": 42, "month_time": 7},
	}
	server, _ := newG5TSTestServer(t, responses, map[string]bool{
		"get_wwandst_monthlimit": true,
		"get_wwandst_clearday":   true,
	})
	defer server.Close()

	client, err := g5ts.New(server.URL)
	if err != nil {
		t.Fatalf("create G5TS client: %v", err)
	}
	exporter := newTestExporter(client, "g5ts")
	exporter.collectOnce()
	families := gatherMetrics(t, exporter)

	assertMetric(t, families, "zte_cpe_scrape_success", nil, 1)
	assertMetric(t, families, "zte_cpe_monthly_traffic_bytes", map[string]string{"model": "g5ts", "direction": "tx"}, 42)
	assertMetric(t, families, "zte_cpe_monthly_connected_time_seconds", map[string]string{"model": "g5ts"}, 7)
	for _, name := range []string{"zte_cpe_monthly_limit_enabled", "zte_cpe_monthly_limit_value", "zte_cpe_monthly_reset_day"} {
		if family := families[name]; family != nil && len(family.Metric) > 0 {
			t.Errorf("metric %s emitted despite unavailable endpoint", name)
		}
	}
}

type legacyRouter struct {
	router.RouterClient
	status   json.RawMessage
	netInfo  json.RawMessage
	simInfo  json.RawMessage
	devInfo  json.RawMessage
	loggedIn bool
}

var _ router.RouterClient = (*legacyRouter)(nil)

func (l *legacyRouter) Login(context.Context, string) error { l.loggedIn = true; return nil }
func (l *legacyRouter) DeveloperLogin(context.Context, string) error {
	return &router.ErrNotSupported{Method: "developer_login"}
}
func (l *legacyRouter) GetStatus(context.Context) (json.RawMessage, error) { return l.status, nil }
func (l *legacyRouter) GetNetworkInfo(context.Context) (json.RawMessage, error) {
	return l.netInfo, nil
}
func (l *legacyRouter) GetSIMInfo(context.Context) (json.RawMessage, error)    { return l.simInfo, nil }
func (l *legacyRouter) GetDeviceInfo(context.Context) (json.RawMessage, error) { return l.devInfo, nil }
func (l *legacyRouter) GetConnectedDevices(context.Context) (json.RawMessage, error) {
	return json.RawMessage(`[]`), nil
}
func (l *legacyRouter) GetDHCPSettings(context.Context) (*router.DhcpSettings, error) {
	return nil, &router.ErrNotSupported{Method: "dhcp"}
}
func (l *legacyRouter) GetMTUSettings(context.Context) (*router.MtuSettings, error) {
	return nil, &router.ErrNotSupported{Method: "mtu"}
}
func (l *legacyRouter) GetVersion(context.Context) (string, string, error) { return "hw", "fw", nil }
func (l *legacyRouter) GetCPUTemp(context.Context) (int, error)            { return 0, nil }
func (l *legacyRouter) GetThermalPolicy(context.Context) (bool, error) {
	return false, &router.ErrNotSupported{Method: "thermal"}
}

func TestLegacyClientWithoutTrafficInterface(t *testing.T) {
	client := &legacyRouter{
		status:  json.RawMessage(`{"ppp_status":"ppp_disconnected","rssi":-79}`),
		netInfo: json.RawMessage(`{"network_provider":"Legacy Mobile","network_type":"LTE","rssi":"-77","mcc":"310","mnc":"260"}`),
		simInfo: json.RawMessage(`{"sim_status":"ready","pin_remaining":3,"puk_remaining":"10","iccid":"legacy-iccid"}`),
		devInfo: json.RawMessage(`{"device_info":{"IMEI":"legacy-imei","macaddr":"00:11:22:33:44:55"},"common_config":{}}`),
	}
	exporter := NewExporter(func() (router.RouterClient, error) { return client, nil }, "mf289f", "password")
	exporter.collectOnce()
	families := gatherMetrics(t, exporter)

	if !client.loggedIn {
		t.Error("legacy client was not logged in")
	}
	assertMetric(t, families, "zte_cpe_scrape_success", nil, 1)
	assertMetric(t, families, "zte_cpe_sim_ready", map[string]string{"model": "mf289f"}, 1)
	assertMetric(t, families, "zte_cpe_sim_pin_remaining", map[string]string{"model": "mf289f"}, 3)
	assertMetric(t, families, "zte_cpe_sim_puk_remaining", map[string]string{"model": "mf289f"}, 10)
	assertMetric(t, families, "zte_cpe_signal_rssi_dbm", map[string]string{"model": "mf289f"}, -77)
	assertMetric(t, families, "zte_cpe_network_connected", map[string]string{"model": "mf289f"}, 0)
	assertMetricLabels(t, families, "zte_cpe_device_info", map[string]string{
		"model": "mf289f", "firmware": "fw", "hardware_version": "hw", "imei": "legacy-imei",
		"mac_address": "00:11:22:33:44:55", "operator": "Legacy Mobile", "network_type": "LTE", "iccid": "legacy-iccid",
	})
	for name := range families {
		if strings.HasPrefix(name, "zte_cpe_monthly_") {
			t.Errorf("legacy client unexpectedly emitted monthly metric %s", name)
		}
	}
}

func TestTrafficContract(t *testing.T) {
	var _ trafficClient = (*g5ts.G5tsClient)(nil)
	for _, desc := range trafficDescs {
		if desc == nil {
			t.Fatal("nil traffic descriptor")
		}
	}
	// Guard against accidentally turning the optional read-only scraper into a
	// configuration API: only these methods belong to the extension interface.
	interfaceType := reflect.TypeOf((*trafficClient)(nil)).Elem()
	var methods []string
	for i := 0; i < interfaceType.NumMethod(); i++ {
		methods = append(methods, interfaceType.Method(i).Name)
	}
	want := []string{"RawTrafficLimit", "TrafficClearDay", "TrafficStats"}
	if !reflect.DeepEqual(methods, want) {
		t.Errorf("traffic interface methods = %v, want %v", methods, want)
	}
}
