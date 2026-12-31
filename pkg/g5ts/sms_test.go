package g5ts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestSMSTextRoundTripRustSamples(t *testing.T) {
	for _, text := range []string{"Hello", "Grüße äöü ß €", "Emoji 😀 ok", "line\nbreak", ""} {
		if got := DecodeSMSText(EncodeSMSText(text)); got != text {
			t.Errorf("round trip %q = %q", text, got)
		}
	}
	if got := EncodeSMSText("Hi"); got != "00480069" {
		t.Errorf("EncodeSMSText(Hi) = %q", got)
	}
	if got := EncodeSMSText("😀"); got != "D83DDE00" {
		t.Errorf("EncodeSMSText(emoji) = %q", got)
	}
	// The web UI drops tab and NUL code units.
	if got := DecodeSMSText("0048000900690000"); got != "Hi" {
		t.Errorf("DecodeSMSText(tab/NUL) = %q", got)
	}
	if got := DecodeSMSText("004123"); got != "A#" {
		t.Errorf("DecodeSMSText(short final chunk) = %q", got)
	}
}

func TestSMSEncodingDetectionRustSamples(t *testing.T) {
	for _, text := range []string{"Hello World 123 äöü", "{[€]}", ""} {
		if got := DetectSMSEncoding(text); got != SMSEncodingGSM7 {
			t.Errorf("DetectSMSEncoding(%q) = %s, want GSM-7", text, got)
		}
	}
	for _, text := range []string{"Привет", "ok 😀"} {
		if got := DetectSMSEncoding(text); got != SMSEncodingUnicode {
			t.Errorf("DetectSMSEncoding(%q) = %s, want Unicode", text, got)
		}
	}
}

func TestSMSDateParsingRustSamples(t *testing.T) {
	date := ParseSMSDate("26,08,24,01,32,59,+8")
	if date == nil || date.Format(time.RFC3339) != "2026-08-24T01:32:59+02:00" {
		t.Fatalf("comma date = %v", date)
	}
	date = ParseSMSDate("25;12;31;23;59;00;-4")
	if date == nil || date.Format(time.RFC3339) != "2025-12-31T23:59:00-01:00" {
		t.Fatalf("semicolon date = %v", date)
	}
	if ParseSMSDate("") != nil || ParseSMSDate("26,13,01,00,00,00,+0") != nil {
		t.Error("invalid SMS date accepted")
	}
	date = ParseSMSDate("26,08,24,01,32,59,+8,trailing")
	if date == nil {
		t.Error("valid date with ignored trailing field rejected")
	}
}

func TestSMSTimeFormattingRustSamples(t *testing.T) {
	for _, test := range []struct {
		offset int
		want   string
	}{
		{2 * 3600, "26;03;05;07;08;09;+2"},
		{-5 * 3600, "26;03;05;07;08;09;-5"},
		{0, "26;03;05;07;08;09;0"},
	} {
		value := time.Date(2026, 3, 5, 7, 8, 9, 0, time.FixedZone("", test.offset))
		if got := FormatSMSTime(value); got != test.want {
			t.Errorf("FormatSMSTime(offset %d) = %q, want %q", test.offset, got, test.want)
		}
	}
}

func TestSMSHelpersRustSamples(t *testing.T) {
	if got := ndssJoinSMSIDs([]uint64{1, 22, 3}); got != "1;22;3;" {
		t.Errorf("join IDs = %q", got)
	}
	if ndssSMSTagFromCode("1") != SMSTagUnread {
		t.Error("tag 1 was not unread")
	}
	if code, err := ndssSMSTagCode(SMSTagDraft); err != nil || code != 4 {
		t.Errorf("draft code = %d, %v", code, err)
	}
	if got := ndssSMSValidityFromCode(json.RawMessage("255")); got != SMSValidityLargest {
		t.Errorf("validity 255 = %s", got)
	}
	if got := ndssSMSValidityFromCode(json.RawMessage("143")); got != SMSValidityTwelveHours {
		t.Errorf("validity 143 = %s", got)
	}
	if !ndssLooksLikeHex16("002B0034") || ndssLooksLikeHex16("+4917") {
		t.Error("hex UTF-16 detection mismatch")
	}
}

func ndssFastSMSTests(t *testing.T) time.Time {
	t.Helper()
	oldPoll, oldTimeout, oldNow := ndssSMSPollInterval, ndssSMSCommandTimeout, ndssSMSNow
	ndssSMSPollInterval = 0
	ndssSMSCommandTimeout = time.Second
	fixed := time.Date(2026, 3, 5, 7, 8, 9, 0, time.FixedZone("", 2*3600))
	ndssSMSNow = func() time.Time { return fixed }
	t.Cleanup(func() {
		ndssSMSPollInterval, ndssSMSCommandTimeout, ndssSMSNow = oldPoll, oldTimeout, oldNow
	})
	return fixed
}

func TestSMSMessagesRustWireSample(t *testing.T) {
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zte_libwms_get_sms_data", Args: map[string]any{
			"page": 0, "data_per_page": 500, "mem_store": 1, "tags": 10, "order_by": "order by id desc",
		}, Result: map[string]any{"messages": []any{map[string]any{
			"id": "7", "number": ndssTestEncrypted(t, EncodeSMSText("+491701234567")),
			"content": ndssTestEncrypted(t, EncodeSMSText("Hello 😀")), "date": "26,08,24,01,32,59,+8",
			"tag": "1", "mem_store": "0", "draft_group_id": "", "received_all_concat_sms": "0",
		}}}},
		ndssExpectedRPC{Module: "uci", Method: "get", Args: map[string]any{"config": "zwrt_wms", "section": "config"}, Result: map[string]any{
			"values": map[string]any{"zte_wms_number_encode": "1"},
		}},
	)
	filterTag := SMSTagRead // nil below lists all; this assertion also exercises tag conversion separately.
	if code, _ := ndssSMSTagCode(filterTag); code != 0 {
		t.Fatal("read tag code mismatch")
	}
	messages, err := client.SMSMessages(context.Background(), SMSFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 {
		t.Fatalf("message count = %d", len(messages))
	}
	message := messages[0]
	if message.ID != 7 || message.Number != "+491701234567" || message.Content != "Hello 😀" {
		t.Fatalf("decoded message = %+v", message)
	}
	if message.Tag != SMSTagUnread || message.Storage != SMSStorageSIM || message.Complete || message.GroupID != nil {
		t.Fatalf("message metadata = %+v", message)
	}
	if message.Timestamp == nil || message.Timestamp.Format(time.RFC3339) != "2026-08-24T01:32:59+02:00" {
		t.Fatalf("message timestamp = %v", message.Timestamp)
	}
}

func TestSMSMessagesFilterAndRawList(t *testing.T) {
	limit := uint32(25)
	tag := SMSTagDraft
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zte_libwms_get_sms_data", Args: map[string]any{
			"page": 0, "data_per_page": 25, "mem_store": 0, "tags": 4, "order_by": "order by id desc",
		}, Result: map[string]any{"messages": ""}},
		ndssExpectedRPC{Module: "uci", Method: "get", Args: map[string]any{"config": "zwrt_wms", "section": "config"}, Result: map[string]any{
			"values": map[string]any{"zte_wms_number_encode": "0"},
		}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zte_libwms_get_sms_data", Args: map[string]any{
			"page": 2, "data_per_page": 10, "mem_store": 1, "tags": 10, "order_by": "order by id asc",
		}, Result: map[string]any{"messages": []any{map[string]any{"id": 9, "number": "cipher", "content": "cipher", "date": ""}}}},
	)
	messages, err := client.SMSMessages(context.Background(), SMSFilter{Storage: SMSStorageSIM, Limit: &limit, Tag: &tag})
	if err != nil || len(messages) != 0 {
		t.Fatalf("filtered empty list = %+v, %v", messages, err)
	}
	raw, err := client.RawSMSMessages(context.Background(), SMSDataCommand{Page: 2, DataPerPage: 10, MemStore: 1, Tags: 10, OrderBy: "order by id asc"})
	if err != nil || len(raw) != 1 || raw[0].ID == nil || *raw[0].ID != 9 || raw[0].Number != "cipher" {
		t.Fatalf("raw messages = %+v, %v", raw, err)
	}
}

func TestSMSStatusReports(t *testing.T) {
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_status_rpt_data", Args: map[string]any{
			"page": 0, "data_per_page": 500,
		}, Result: map[string]any{"messages": []any{map[string]any{
			"id": 5, "number": ndssTestEncrypted(t, "+491701234567"),
			"content": ndssTestEncrypted(t, "DELIVERED"), "date": "26,08,24,01,32,59,+8",
		}}}},
		ndssExpectedRPC{Module: "uci", Method: "get", Args: map[string]any{"config": "zwrt_wms", "section": "config"}, Result: map[string]any{
			"values": map[string]any{"zte_wms_number_encode": "0"},
		}},
	)
	reports, err := client.SMSStatusReports(context.Background())
	if err != nil || len(reports) != 1 {
		t.Fatalf("SMSStatusReports = %+v, %v", reports, err)
	}
	if reports[0].ID != 5 || reports[0].Number != "+491701234567" || reports[0].Content != "DELIVERED" {
		t.Fatalf("status report = %+v", reports[0])
	}
}

func TestSMSSettingsGetSetAndReady(t *testing.T) {
	ndssFastSMSTests(t)
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zte_wms_get_parameter", Args: map[string]any{}, Result: map[string]any{
			"sca": "+491710000000", "tp_validity_period": "173", "status_report_on": "1",
		}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zte_wms_set_parameter", Args: map[string]any{
			"tp_validity_period": "one_day", "sca": "+491710000001", "status_report_on": "0", "mem_store": 1,
		}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_cmd_status", Args: map[string]any{"sms_cmd": 3}, Result: map[string]any{"sms_cmd": 3, "sms_cmd_status_result": 3}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_cmd_status", Args: map[string]any{"sms_cmd": 1}, Result: map[string]any{"sms_cmd": 1, "sms_cmd_status_result": 3}},
	)
	ctx := context.Background()
	settings, err := client.SMSSettings(ctx)
	if err != nil || settings.Validity != SMSValidityOneWeek || settings.CenterNumber != "+491710000000" || !settings.DeliveryReport {
		t.Fatalf("SMSSettings = %+v, %v", settings, err)
	}
	if err := client.SetSMSSettings(ctx, SMSSettings{Validity: SMSValidityOneDay, CenterNumber: "+491710000001"}); err != nil {
		t.Fatal(err)
	}
	ready, err := client.SMSReady(ctx)
	if err != nil || !ready {
		t.Fatalf("SMSReady = %v, %v", ready, err)
	}
}

func TestSMSSendDraftDeleteAndMarkRead(t *testing.T) {
	ndssFastSMSTests(t)
	var client *G5tsClient
	client = ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zte_libwms_send_sms", Check: func(args map[string]any) error {
			if args["encode_type"] != "UNICODE" || args["id"] != "-1" || args["sms_time"] != "26;03;05;07;08;09;+2" {
				return fmt.Errorf("send metadata = %+v", args)
			}
			if err := ndssCheckDecrypted(t, client, args, "number", "+491701"); err != nil {
				return err
			}
			return ndssCheckDecrypted(t, client, args, "message_body", EncodeSMSText("Hello 😀"))
		}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_cmd_status", Args: map[string]any{"sms_cmd": 4}, Result: map[string]any{"sms_cmd_status_result": 1}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_cmd_status", Args: map[string]any{"sms_cmd": 4}, Result: map[string]any{"sms_cmd_status_result": 3}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zte_libwms_send_sms", Check: func(args map[string]any) error {
			return ndssCheckDecrypted(t, client, args, "number", "+491702")
		}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_cmd_status", Args: map[string]any{"sms_cmd": 4}, Result: map[string]any{"sms_cmd_status_result": 3}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_write_sms", Check: func(args map[string]any) error {
			if args["index"].(json.Number).String() != "42" || args["encode_type"] != "GSM7_default" || args["draft_group_id"] != "" {
				return fmt.Errorf("draft metadata = %+v", args)
			}
			if err := ndssCheckDecrypted(t, client, args, "number", "+491701;+491702;"); err != nil {
				return err
			}
			return ndssCheckDecrypted(t, client, args, "message", EncodeSMSText("Draft"))
		}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_cmd_status", Args: map[string]any{"sms_cmd": 5}, Result: map[string]any{"sms_cmd_status_result": 3}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_delete_sms", Args: map[string]any{"id": "1;22;3;"}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_cmd_status", Args: map[string]any{"sms_cmd": 6}, Result: map[string]any{"sms_cmd_status_result": 3}},
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_modify_tag", Args: map[string]any{"id": "1;22;3;", "tag": 0}},
	)
	ctx := context.Background()
	if err := client.SendSMS(ctx, []string{"+491701", "+491702"}, "Hello 😀"); err != nil {
		t.Fatal(err)
	}
	replace := uint64(42)
	if err := client.SaveSMSDraft(ctx, []string{"+491701", "+491702"}, "Draft", &replace); err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteSMS(ctx, []uint64{1, 22, 3}); err != nil {
		t.Fatal(err)
	}
	if err := client.MarkSMSRead(ctx, []uint64{1, 22, 3}); err != nil {
		t.Fatal(err)
	}
}

func TestSMSCapacity(t *testing.T) {
	client := ndssNewTestClient(t, ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_wms_capacity", Args: map[string]any{}, Result: map[string]any{
		"sms_nv_total": "100", "sms_nv_rev_total": "10", "sms_nv_send_total": 5,
		"sms_nv_draftbox_total": "2", "sms_dev_unread_num": "3", "sms_sim_total": "20",
		"sms_sim_rev_total": "4", "sms_sim_send_total": "3", "sms_sim_draftbox_total": "1",
		"sms_sim_unread_num": "-1",
	}})
	capacity, err := client.SMSCapacity(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if capacity.DeviceTotal != 100 || capacity.DeviceUsed() != 17 || capacity.DeviceUnread != 3 ||
		capacity.SIMUsed() != 8 || capacity.SIMUnread != 0 {
		t.Fatalf("SMS capacity = %+v", capacity)
	}
}

func TestSMSAsyncFailureAndContextCancellation(t *testing.T) {
	ndssFastSMSTests(t)
	client := ndssNewTestClient(t,
		ndssExpectedRPC{Module: "zwrt_wms", Method: "zwrt_wms_get_cmd_status", Args: map[string]any{"sms_cmd": 6}, Result: map[string]any{"sms_cmd_status_result": 2}},
	)
	if err := client.WaitSMSCommand(context.Background(), SMSCommandDelete); err == nil || !strings.Contains(err.Error(), "failure") {
		t.Fatalf("WaitSMSCommand failure = %v", err)
	}

	noCalls := ndssNewTestClient(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	oldPoll := ndssSMSPollInterval
	ndssSMSPollInterval = time.Hour
	defer func() { ndssSMSPollInterval = oldPoll }()
	if err := noCalls.WaitSMSCommand(ctx, SMSCommandSend); !errors.Is(err, context.Canceled) {
		t.Fatalf("WaitSMSCommand cancellation = %v", err)
	}
}

func TestSMSEmptyOperationsDoNotCallRouter(t *testing.T) {
	client := ndssNewTestClient(t)
	ctx := context.Background()
	if err := client.SendSMS(ctx, nil, "message"); err == nil {
		t.Error("empty recipient list accepted")
	}
	if err := client.DeleteSMS(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := client.MarkSMSRead(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := client.SetSMSSettings(ctx, SMSSettings{}); err == nil {
		t.Error("invalid zero validity accepted")
	}
}
