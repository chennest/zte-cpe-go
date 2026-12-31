package g5ts

import "encoding/json"

// RouterSetPingDiagnoseCommand starts or clears ping diagnostics.
type RouterSetPingDiagnoseCommand struct {
	PingTarget string `json:"ping_target"`
	PingAction string `json:"ping_action"`
}

func (*RouterSetPingDiagnoseCommand) Module() string      { return "zwrt_router.api" }
func (*RouterSetPingDiagnoseCommand) Method() string      { return "router_set_ping_diagnose" }
func (*RouterSetPingDiagnoseCommand) Authenticated() bool { return true }

// RouterSetTracerouteDiagnoseCommand starts or clears traceroute diagnostics.
type RouterSetTracerouteDiagnoseCommand struct {
	TracerouteTarget string `json:"traceroute_target"`
	TracerouteAction string `json:"traceroute_action"`
}

func (*RouterSetTracerouteDiagnoseCommand) Module() string { return "zwrt_router.api" }
func (*RouterSetTracerouteDiagnoseCommand) Method() string {
	return "router_set_traceroute_diagnose"
}
func (*RouterSetTracerouteDiagnoseCommand) Authenticated() bool { return true }

// RouterGetSyslogCommand performs one key-log action per request.
type RouterGetSyslogCommand struct {
	KeyLogType        *string `json:"keylog_type,omitempty"`
	TarKeyLog         *string `json:"tar_keylog,omitempty"`
	ClearFilterKeyLog *string `json:"clear_filter_keylog,omitempty"`
}

func (*RouterGetSyslogCommand) Module() string      { return "zwrt_router.api" }
func (*RouterGetSyslogCommand) Method() string      { return "router_get_syslog" }
func (*RouterGetSyslogCommand) Authenticated() bool { return true }

// RouterSetSyslogCommand changes the system log level.
type RouterSetSyslogCommand struct {
	SyslogLevel string `json:"syslog_level"`
}

func (*RouterSetSyslogCommand) Module() string      { return "zwrt_router.api" }
func (*RouterSetSyslogCommand) Method() string      { return "router_set_syslog" }
func (*RouterSetSyslogCommand) Authenticated() bool { return true }

// RouterSetWatchdogCommand changes link watchdog settings. Parameters are
// omitted when disabled.
type RouterSetWatchdogCommand struct {
	Enable    bool    `json:"enable"`
	URL       *string `json:"url,omitempty"`
	PingTimes *uint32 `json:"ping_times,omitempty"`
	TimeGap   *uint32 `json:"time_gap,omitempty"`
}

func (*RouterSetWatchdogCommand) Module() string      { return "zwrt_router.api" }
func (*RouterSetWatchdogCommand) Method() string      { return "router_set_watchdog" }
func (*RouterSetWatchdogCommand) Authenticated() bool { return true }
func (c RouterSetWatchdogCommand) MarshalJSON() ([]byte, error) {
	out := map[string]any{"enable": deviceBoolInt(c.Enable)}
	if c.URL != nil {
		out["url"] = *c.URL
	}
	if c.PingTimes != nil {
		out["ping_times"] = *c.PingTimes
	}
	if c.TimeGap != nil {
		out["time_gap"] = *c.TimeGap
	}
	return json.Marshal(out)
}

// RouterWebUICatchModemLogCommand starts or stops modem log capture.
type RouterWebUICatchModemLogCommand struct {
	Action int `json:"action"`
}

func (*RouterWebUICatchModemLogCommand) Module() string { return "zwrt_router.api" }
func (*RouterWebUICatchModemLogCommand) Method() string {
	return "router_webui_catch_modemlog"
}
func (*RouterWebUICatchModemLogCommand) Authenticated() bool { return true }

// RouterWebUICatchTcpdumpCommand starts or stops packet capture.
type RouterWebUICatchTcpdumpCommand struct {
	Action int     `json:"action"`
	IfName *string `json:"ifname,omitempty"`
	Size   *uint32 `json:"size,omitempty"`
}

func (*RouterWebUICatchTcpdumpCommand) Module() string { return "zwrt_router.api" }
func (*RouterWebUICatchTcpdumpCommand) Method() string {
	return "router_webui_catch_tcpdump"
}
func (*RouterWebUICatchTcpdumpCommand) Authenticated() bool { return true }

// RouterWebUICatchLogCheckKeyCommand checks a tracing-tool license key.
type RouterWebUICatchLogCheckKeyCommand struct {
	KeyValue string `json:"keyvalue"`
}

func (*RouterWebUICatchLogCheckKeyCommand) Module() string { return "zwrt_router.api" }
func (*RouterWebUICatchLogCheckKeyCommand) Method() string {
	return "router_webui_catchlog_check_key"
}
func (*RouterWebUICatchLogCheckKeyCommand) Authenticated() bool { return true }

// RouterAfterSalesSaveLogCommand controls after-sales log collection.
type RouterAfterSalesSaveLogCommand struct {
	Enable bool `json:"enable"`
}

func (*RouterAfterSalesSaveLogCommand) Module() string      { return "zwrt_router.api" }
func (*RouterAfterSalesSaveLogCommand) Method() string      { return "router_after_sales_save_log" }
func (*RouterAfterSalesSaveLogCommand) Authenticated() bool { return true }
func (c RouterAfterSalesSaveLogCommand) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]int{"enable": deviceBoolInt(c.Enable)})
}
