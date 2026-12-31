package g5ts

import (
	"context"
	"encoding/json"
	"testing"
)

func TestQoSRustSamples(t *testing.T) {
	var settings QoSSettings
	if err := json.Unmarshal([]byte(`{
		"upload_total_limit_rate":"100", "upload_total_limit_unit":"4",
		"download_total_limit_rate":100, "download_total_limit_unit":"4",
		"qos_smart_switch":"1", "qos_smart_pri_type":"2"
	}`), &settings); err != nil {
		t.Fatal(err)
	}
	if flqdStringValue(settings.DownloadTotalLimitRate) != "100" {
		t.Fatalf("numeric QoS rate was not converted to a string: %#v", settings)
	}
	var empty QoSSettings
	if err := json.Unmarshal([]byte(`{}`), &empty); err != nil || empty.QoSSmartSwitch != nil {
		t.Fatalf("empty QoS response should preserve nil options: %#v, %v", empty, err)
	}

	get := &RouterGetQoSCommand{}
	if get.Module() != "zwrt_router.api" || get.Method() != "router_get_qos" {
		t.Fatal("unexpected QoS get command")
	}
	flqdAssertJSON(t, flqdMarshalCommand(t, get), []byte(`{}`))
	set := &RouterSetQoSCommand{UploadTotalLimitRate: flqdStringPointer("100"), UploadTotalLimitUnit: flqdStringPointer("4"), QoSSmartSwitch: flqdStringPointer("1")}
	if set.Method() != "router_set_qos" {
		t.Fatal("unexpected QoS set command")
	}
	flqdAssertJSON(t, flqdMarshalCommand(t, set), []byte(`{"upload_total_limit_rate":"100","upload_total_limit_unit":"4","qos_smart_switch":"1"}`))
}

func TestQoSSetOnlySendsSelectedFields(t *testing.T) {
	settings := &QoSSettings{
		UploadTotalLimitRate: flqdStringPointer("100"), UploadTotalLimitUnit: flqdStringPointer("4"),
		QoSSmartSwitch: flqdStringPointer("1"), Extra: map[string]any{"not_forwarded": true},
	}
	client, mock := newFlqdTestRouter(t, func(call flqdTestCall) any { return settings })
	ctx := context.Background()
	got, err := client.QoSSettings(ctx)
	if err != nil || flqdStringValue(got.UploadTotalLimitRate) != "100" {
		t.Fatalf("unexpected QoS settings: %#v, %v", got, err)
	}
	if err := client.QoSSetSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	if err := client.QoSSetSettings(ctx, &QoSSettings{}); err != nil {
		t.Fatal(err)
	}
	calls := mock.Calls()
	flqdAssertCall(t, calls[0], "zwrt_router.api", "router_get_qos", `{}`)
	flqdAssertCall(t, calls[1], "zwrt_router.api", "router_set_qos", `{"upload_total_limit_rate":"100","upload_total_limit_unit":"4","qos_smart_switch":"1"}`)
	flqdAssertCall(t, calls[2], "zwrt_router.api", "router_set_qos", `{}`)
}
