package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const systemLocalTimeLayout = "2006-01-02 15:04:05"

// SysTime contains the router's local time.
type SysTime struct {
	LocalTime *string        `json:"localtime"`
	Extra     map[string]any `json:"-"`
}

// Parse parses the YYYY-MM-DD hh:mm:ss local time. Its location is UTC because
// the router response does not carry a zone; use Date/Day/Hour for naive fields.
func (s SysTime) Parse() (time.Time, error) {
	if s.LocalTime == nil {
		return time.Time{}, fmt.Errorf("router local time is missing")
	}
	parsed, err := time.Parse(systemLocalTimeLayout, *s.LocalTime)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid router local time: %w", err)
	}
	return parsed, nil
}

// SysTimeMode identifies the active clock source: SNTP, NITZ, MANUAL or NULL.
type SysTimeMode struct {
	SysTimeMode *string        `json:"systime_mode"`
	Extra       map[string]any `json:"-"`
}

// SNTPSyncState reports whether SNTP synchronization completed.
type SNTPSyncState struct {
	SNTPSyncDone *bool          `json:"sntp_syn_done"`
	Extra        map[string]any `json:"-"`
}

// DSTRule is the default daylight-saving rule of a time zone.
type DSTRule struct {
	DSTEnable *bool          `json:"dst_enable"`
	DSTStart  *string        `json:"dst_start"`
	DSTEnd    *string        `json:"dst_end"`
	DSTBias   *string        `json:"dst_bias"`
	Extra     map[string]any `json:"-"`
}

// SNTPSettings is UCI zwrt_zte_sntp.settings.
type SNTPSettings struct {
	TimeSetMode     *string        `json:"time_set_mode"`
	Timezone        *string        `json:"timezone"`
	DSTEnable       *bool          `json:"dst_enable"`
	DSTStartTime    *string        `json:"dst_start_time"`
	DSTEndTime      *string        `json:"dst_end_time"`
	DSTBias         *string        `json:"dst_bias"`
	Server0         *string        `json:"server0"`
	Server1         *string        `json:"server1"`
	Server2         *string        `json:"server2"`
	Server3         *string        `json:"server3"`
	Server4         *string        `json:"server4"`
	OtherServer0    *string        `json:"other_server0"`
	OtherServer1    *string        `json:"other_server1"`
	OtherServer2    *string        `json:"other_server2"`
	OtherServer3    *string        `json:"other_server3"`
	OtherServer4    *string        `json:"other_server4"`
	AutoTZDSTSwitch *bool          `json:"auto_tz_dst_switch"`
	Extra           map[string]any `json:"-"`
}

// ServerList returns the non-empty predefined server_list1 through server_list7.
func (s SNTPSettings) ServerList() []string {
	var out []string
	for i := 1; i <= 7; i++ {
		value, ok := s.Extra[fmt.Sprintf("server_list%d", i)].(string)
		if ok && value != "" {
			out = append(out, value)
		}
	}
	return out
}

// SNTPStatus is UCI zwrt_zte_sntp.status.
type SNTPStatus struct {
	SysTimeMode  *string        `json:"systime_mode"`
	SyncDone     *bool          `json:"syn_done"`
	SNTPDBCopied *bool          `json:"sntp_db_copied"`
	Extra        map[string]any `json:"-"`
}

// AutoTimeSettings configures automatic time. Servers has up to three entries;
// non-predefined entries are sent as Other plus other_serverN.
type AutoTimeSettings struct {
	Timezone  string    `json:"timezone"`
	DSTEnable bool      `json:"dst_enable"`
	DSTStart  string    `json:"dst_start"`
	DSTEnd    string    `json:"dst_end"`
	DSTBias   string    `json:"dst_bias"`
	Servers   [3]string `json:"servers"`
}

// NewAutoTimeSettings converts UCI SNTP settings into an editable update value.
func NewAutoTimeSettings(settings SNTPSettings) AutoTimeSettings {
	pick := func(server, other *string) string {
		if server != nil && *server == "Other" {
			return maintenanceString(other)
		}
		return maintenanceString(server)
	}
	return AutoTimeSettings{
		Timezone: maintenanceString(settings.Timezone), DSTEnable: maintenanceBool(settings.DSTEnable),
		DSTStart: maintenanceString(settings.DSTStartTime), DSTEnd: maintenanceString(settings.DSTEndTime),
		DSTBias: maintenanceString(settings.DSTBias),
		Servers: [3]string{
			pick(settings.Server0, settings.OtherServer0),
			pick(settings.Server1, settings.OtherServer1),
			pick(settings.Server2, settings.OtherServer2),
		},
	}
}

func (a AutoTimeSettings) command(predefined []string) *SetAutoTimeCommand {
	split := func(server string) (string, string) {
		if server == "" {
			return "", ""
		}
		for _, candidate := range predefined {
			if server == candidate {
				return server, ""
			}
		}
		return "Other", server
	}
	server0, other0 := split(a.Servers[0])
	server1, other1 := split(a.Servers[1])
	server2, other2 := split(a.Servers[2])
	return &SetAutoTimeCommand{
		Timezone: a.Timezone, DSTEnable: a.DSTEnable, DSTStartTime: a.DSTStart,
		DSTEndTime: a.DSTEnd, DSTBias: a.DSTBias,
		Server0: server0, Server1: server1, Server2: server2,
		OtherServer0: other0, OtherServer1: other1, OtherServer2: other2,
	}
}

func (s *SysTime) UnmarshalJSON(data []byte) error { return maintenanceDecodeJSON(data, s) }
func (s SysTime) MarshalJSON() ([]byte, error)     { return maintenanceEncodeJSON(s) }
func (s *SysTimeMode) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, s)
}
func (s SysTimeMode) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(s) }
func (s *SNTPSyncState) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, s)
}
func (s SNTPSyncState) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(s) }
func (d *DSTRule) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for canonical, alias := range map[string]string{"dst_start": "dst_start_time", "dst_end": "dst_end_time"} {
		if _, exists := fields[canonical]; !exists {
			if value, ok := fields[alias]; ok {
				fields[canonical] = value
				delete(fields, alias)
			}
		}
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return maintenanceDecodeJSON(normalized, d)
}
func (d DSTRule) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(d) }
func (s *SNTPSettings) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, s)
}
func (s SNTPSettings) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(s) }
func (s *SNTPStatus) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, s)
}
func (s SNTPStatus) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(s) }

// SystemTime reads the router's current local time.
func (c *G5tsClient) SystemTime(ctx context.Context) (SysTime, error) {
	var out SysTime
	if err := c.maintenanceCall(ctx, &GetSysTimeCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get system time: %w", err)
	}
	return out, nil
}

// SystemTimeMode reads the current clock source.
func (c *G5tsClient) SystemTimeMode(ctx context.Context) (SysTimeMode, error) {
	var out SysTimeMode
	if err := c.maintenanceCall(ctx, &GetSysTimeModeCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get system time mode: %w", err)
	}
	return out, nil
}

// SNTPSyncState reads SNTP synchronization state.
func (c *G5tsClient) SNTPSyncState(ctx context.Context) (SNTPSyncState, error) {
	var out SNTPSyncState
	if err := c.maintenanceCall(ctx, &GetSNTPSyncStateCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get SNTP sync state: %w", err)
	}
	return out, nil
}

// DSTRule reads a time zone's default daylight-saving rule.
func (c *G5tsClient) DSTRule(ctx context.Context, timezone string) (DSTRule, error) {
	var out DSTRule
	if err := c.maintenanceCall(ctx, &GetDSTByIndexCommand{DSTTZ: timezone}, &out); err != nil {
		return out, fmt.Errorf("failed to get DST rule: %w", err)
	}
	return out, nil
}

// SNTPSettings reads automatic and manual clock settings.
func (c *G5tsClient) SNTPSettings(ctx context.Context) (SNTPSettings, error) {
	var out SNTPSettings
	if err := c.maintenanceUCISection(ctx, "zwrt_zte_sntp", "settings", &out); err != nil {
		return out, err
	}
	return out, nil
}

// SNTPStatus reads clock synchronization status.
func (c *G5tsClient) SNTPStatus(ctx context.Context) (SNTPStatus, error) {
	var out SNTPStatus
	if err := c.maintenanceUCISection(ctx, "zwrt_zte_sntp", "status", &out); err != nil {
		return out, err
	}
	return out, nil
}

// SetAutoTime configures automatic time. Failure to retrieve the optional
// predefined server list is ignored, matching the Rust implementation.
func (c *G5tsClient) SetAutoTime(ctx context.Context, settings AutoTimeSettings) error {
	predefined, err := c.SNTPSettings(ctx)
	if err != nil {
		predefined = SNTPSettings{}
	}
	if err := c.maintenanceCall(ctx, settings.command(predefined.ServerList()), nil); err != nil {
		return fmt.Errorf("failed to set automatic time: %w", err)
	}
	return nil
}

// SetManualTime sets the local clock, preserving seconds from the supplied time.
func (c *G5tsClient) SetManualTime(ctx context.Context, value time.Time) error {
	command := &SetManualTimeCommand{
		Year: value.Year(), Month: int(value.Month()), Day: value.Day(),
		Hour: value.Hour(), Minute: value.Minute(), Second: value.Second(),
	}
	if err := c.maintenanceCall(ctx, command, nil); err != nil {
		return fmt.Errorf("failed to set manual time: %w", err)
	}
	return nil
}
