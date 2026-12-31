package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

var ParentalWeekdays = [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

type PctrlRule struct {
	Section   string                     `json:"section"`
	Weekdays  *string                    `json:"weekdays"`
	StartTime *string                    `json:"start_time"`
	StopTime  *string                    `json:"stop_time"`
	Enabled   *bool                      `json:"enabled"`
	Extra     map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *PctrlRule) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v PctrlRule) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type PctrlSchedule struct {
	Weekdays []string `json:"weekdays"`
	Start    string   `json:"start"`
	Stop     string   `json:"stop"`
	Enabled  bool     `json:"enabled"`
}

type pctrlMACsRaw struct {
	MACs []string `json:"macs"`
}

func (v *pctrlMACsRaw) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }

func NormalizeWeekdays(days []string) (string, error) {
	var picked [7]bool
	for _, day := range days {
		matched := false
		for i, weekday := range ParentalWeekdays {
			if strings.EqualFold(strings.TrimSpace(day), weekday) {
				picked[i], matched = true, true
				break
			}
		}
		if !matched {
			return "", fmt.Errorf("unknown weekday %q, expected one of %s", day, strings.Join(ParentalWeekdays[:], ", "))
		}
	}
	out := make([]string, 0, 7)
	for i, selected := range picked {
		if selected {
			out = append(out, ParentalWeekdays[i])
		}
	}
	if len(out) == 0 {
		return "", fmt.Errorf("no weekday given")
	}
	return strings.Join(out, " "), nil
}
func parsePctrlRules(data json.RawMessage) ([]PctrlRule, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return []PctrlRule{}, nil
	}
	sections := make([]string, 0, len(object))
	for section, raw := range object {
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) == nil && fields != nil {
			sections = append(sections, section)
		}
	}
	sort.Strings(sections)
	rules := make([]PctrlRule, 0, len(sections))
	for _, section := range sections {
		var rule PctrlRule
		if err := json.Unmarshal(object[section], &rule); err != nil {
			return nil, fmt.Errorf("failed to parse parental control rule %s: %w", section, err)
		}
		rule.Section = section
		rules = append(rules, rule)
	}
	return rules, nil
}
func (c *G5tsClient) ParentalRules(ctx context.Context, mac string) ([]PctrlRule, error) {
	raw, err := c.raw(ctx, "zwrt_router.api", "router_get_pctrl_by_mac", &RouterGetPctrlByMACCommand{SrcMAC: mac})
	if err != nil {
		return nil, fmt.Errorf("failed to get parental control rules: %w", err)
	}
	return parsePctrlRules(raw)
}
func (c *G5tsClient) ParentalMACs(ctx context.Context) ([]string, error) {
	var out pctrlMACsRaw
	if err := callPortCommand(ctx, c, &RouterGetMACsSettedPctrlCommand{}, &out); err != nil {
		return nil, fmt.Errorf("failed to get devices with parental control: %w", err)
	}
	if out.MACs == nil {
		out.MACs = []string{}
	}
	return out.MACs, nil
}
func (c *G5tsClient) parentalCommand(mac, section string, schedule PctrlSchedule, action PctrlAction) (*RouterSetPctrlCommand, error) {
	weekdays, err := NormalizeWeekdays(schedule.Weekdays)
	if err != nil {
		return nil, err
	}
	start, err := NormalizeHHMM(schedule.Start)
	if err != nil {
		return nil, err
	}
	stop, err := NormalizeHHMM(schedule.Stop)
	if err != nil {
		return nil, err
	}
	command := &RouterSetPctrlCommand{Action: action, SrcMAC: mac, Weekdays: weekdays, StartTime: start, StopTime: stop, Enabled: portPtr(schedule.Enabled)}
	if action == PctrlActionModify {
		command.SectionID = []string{section}
	}
	return command, nil
}
func (c *G5tsClient) ParentalAddRule(ctx context.Context, mac string, schedule PctrlSchedule) error {
	command, err := c.parentalCommand(mac, "", schedule, PctrlActionAdd)
	if err != nil {
		return err
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to add parental control rule: %w", err)
	}
	return nil
}
func (c *G5tsClient) ParentalModifyRule(ctx context.Context, mac, section string, schedule PctrlSchedule) error {
	command, err := c.parentalCommand(mac, section, schedule, PctrlActionModify)
	if err != nil {
		return err
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to change parental control rule: %w", err)
	}
	return nil
}
func (c *G5tsClient) ParentalDeleteRule(ctx context.Context, section string) error {
	command := &RouterSetPctrlCommand{Action: PctrlActionDelete, SectionID: []string{section}}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to delete parental control rule: %w", err)
	}
	return nil
}
func (c *G5tsClient) ParentalClear(ctx context.Context, mac string) error {
	if err := callPortCommand(ctx, c, &RouterDeletePctrlByMACCommand{SrcMAC: mac}, nil); err != nil {
		return fmt.Errorf("failed to delete parental control rules: %w", err)
	}
	return nil
}
