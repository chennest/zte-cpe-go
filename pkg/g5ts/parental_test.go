package g5ts

import (
	"context"
	"testing"
)

func TestParentalRulesSortedAndLenient(t *testing.T) {
	mac := "AA:BB:CC:DD:EE:FF"
	client, _ := newPortMockClient(t, func(call portRPCCall) any {
		switch call.Key() {
		case "zwrt_router.api.router_get_pctrl_by_mac":
			assertPortJSON(t, call.Args, `{"src_mac":"AA:BB:CC:DD:EE:FF"}`)
			return map[string]any{
				"cfg2":     map[string]any{"weekdays": "Sat Sun", "start_time": "10:00", "stop_time": "12:00", "enabled": "0"},
				"cfg1":     map[string]any{"weekdays": "Mon Tue", "start_time": "08:00", "stop_time": "20:30", "enabled": 1},
				"metadata": "ignored",
			}
		case "zwrt_router.api.router_get_macs_setted_pctrl":
			return map[string]any{"macs": ""}
		default:
			t.Errorf("unexpected RPC %s", call.Key())
			return map[string]any{}
		}
	})
	ctx := context.Background()
	rules, err := client.ParentalRules(ctx, mac)
	if err != nil || len(rules) != 2 {
		t.Fatalf("rules = %+v, %v", rules, err)
	}
	if rules[0].Section != "cfg1" || rules[0].Enabled == nil || !*rules[0].Enabled || rules[1].Weekdays == nil || *rules[1].Weekdays != "Sat Sun" {
		t.Fatalf("rules = %+v", rules)
	}
	macs, err := client.ParentalMACs(ctx)
	if err != nil || macs == nil || len(macs) != 0 {
		t.Fatalf("MACs = %#v, %v", macs, err)
	}
}

func TestParentalAddModifyDeleteAndValidation(t *testing.T) {
	client, mock := newPortMockClient(t, func(call portRPCCall) any { return map[string]any{} })
	ctx := context.Background()
	mac := "AA:BB:CC:DD:EE:FF"
	schedule := PctrlSchedule{Weekdays: []string{"sat", "Mon", "SUN"}, Start: "8:5", Stop: "20:30", Enabled: true}
	if err := client.ParentalAddRule(ctx, mac, schedule); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"action":"add","src_mac":"AA:BB:CC:DD:EE:FF","weekdays":"Sun Mon Sat","start_time":"08:05","stop_time":"20:30","enabled":1}`)
	if err := client.ParentalModifyRule(ctx, mac, "cfg1", PctrlSchedule{Weekdays: []string{"Sun"}, Start: "00:00", Stop: "23:59"}); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"action":"modify","src_mac":"AA:BB:CC:DD:EE:FF","weekdays":"Sun","start_time":"00:00","stop_time":"23:59","enabled":0,"section_id":["cfg1"]}`)
	if err := client.ParentalDeleteRule(ctx, "cfg1"); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"action":"delete","section_id":["cfg1"]}`)
	if err := client.ParentalClear(ctx, mac); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"src_mac":"AA:BB:CC:DD:EE:FF"}`)
	before := len(mock.Calls())
	if err := client.ParentalAddRule(ctx, mac, PctrlSchedule{Weekdays: []string{"Monday"}, Start: "08:00", Stop: "20:00"}); err == nil {
		t.Fatal("invalid weekday accepted")
	}
	if err := client.ParentalAddRule(ctx, mac, PctrlSchedule{Weekdays: nil, Start: "08:00", Stop: "20:00"}); err == nil {
		t.Fatal("empty weekdays accepted")
	}
	if _, err := NormalizeWeekdays([]string{"fri", "FRI"}); err != nil {
		t.Fatal(err)
	}
	if got, err := NormalizeWeekdays([]string{"fri", "FRI"}); err != nil || got != "Fri" {
		t.Fatalf("dedup = %q, %v", got, err)
	}
	if len(mock.Calls()) != before {
		t.Fatal("validation errors sent requests")
	}
}

func TestParseParentalRulesNonObject(t *testing.T) {
	rules, err := parsePctrlRules([]byte(`[]`))
	if err != nil || rules == nil || len(rules) != 0 {
		t.Fatalf("non-object = %#v, %v", rules, err)
	}
}
