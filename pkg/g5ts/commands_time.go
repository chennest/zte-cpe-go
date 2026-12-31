package g5ts

import "encoding/json"

// GetSysTimeCommand reads local time.
type GetSysTimeCommand struct{}

func (*GetSysTimeCommand) Module() string      { return "zwrt_sntp" }
func (*GetSysTimeCommand) Method() string      { return "get_systime" }
func (*GetSysTimeCommand) Authenticated() bool { return true }

// GetSysTimeModeCommand reads the active clock source.
type GetSysTimeModeCommand struct{}

func (*GetSysTimeModeCommand) Module() string      { return "zwrt_sntp" }
func (*GetSysTimeModeCommand) Method() string      { return "get_systime_mode" }
func (*GetSysTimeModeCommand) Authenticated() bool { return true }

// GetSNTPSyncStateCommand reads SNTP synchronization state.
type GetSNTPSyncStateCommand struct{}

func (*GetSNTPSyncStateCommand) Module() string      { return "zwrt_sntp" }
func (*GetSNTPSyncStateCommand) Method() string      { return "get_sync_state" }
func (*GetSNTPSyncStateCommand) Authenticated() bool { return true }

// GetDSTByIndexCommand reads a time zone's default DST rule.
type GetDSTByIndexCommand struct {
	DSTTZ string `json:"dst_tz"`
}

func (*GetDSTByIndexCommand) Module() string      { return "zwrt_sntp" }
func (*GetDSTByIndexCommand) Method() string      { return "get_dst_by_index" }
func (*GetDSTByIndexCommand) Authenticated() bool { return true }

// SetAutoTimeCommand configures SNTP, time zone and daylight saving.
type SetAutoTimeCommand struct {
	Timezone     string `json:"timezone"`
	DSTEnable    bool   `json:"dst_enable"`
	DSTStartTime string `json:"dst_start_time"`
	DSTEndTime   string `json:"dst_end_time"`
	DSTBias      string `json:"dst_bias"`
	Server0      string `json:"server0"`
	Server1      string `json:"server1"`
	Server2      string `json:"server2"`
	OtherServer0 string `json:"other_server0"`
	OtherServer1 string `json:"other_server1"`
	OtherServer2 string `json:"other_server2"`
}

func (*SetAutoTimeCommand) Module() string      { return "zwrt_sntp" }
func (*SetAutoTimeCommand) Method() string      { return "set_auto_time" }
func (*SetAutoTimeCommand) Authenticated() bool { return true }
func (c SetAutoTimeCommand) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{
		"timezone": c.Timezone, "dst_enable": deviceBoolString(c.DSTEnable),
		"dst_start_time": c.DSTStartTime, "dst_end_time": c.DSTEndTime, "dst_bias": c.DSTBias,
		"server0": c.Server0, "server1": c.Server1, "server2": c.Server2,
		"other_server0": c.OtherServer0, "other_server1": c.OtherServer1, "other_server2": c.OtherServer2,
	})
}

// SetManualTimeCommand sets local clock fields.
type SetManualTimeCommand struct {
	Year   int `json:"year"`
	Month  int `json:"month"`
	Day    int `json:"day"`
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
	Second int `json:"second"`
}

func (*SetManualTimeCommand) Module() string      { return "zwrt_sntp" }
func (*SetManualTimeCommand) Method() string      { return "set_manual_time" }
func (*SetManualTimeCommand) Authenticated() bool { return true }
