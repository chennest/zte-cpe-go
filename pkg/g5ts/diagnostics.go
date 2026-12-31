package g5ts

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	diagnosticsPingLogPath       = "log/PingMessages"
	diagnosticsTracerouteLogPath = "log/TracerouteMessages"
	diagnosticsKeyLogTextPath    = "log/keylog/keylog.type"
	diagnosticsKeyLogDirectory   = "log/keylog/"
	diagnosticsArchivePoll       = time.Second
	diagnosticsArchiveTimeout    = 120 * time.Second
	diagnosticsWatchdogDelay     = 10 * time.Second
)

// SyslogConfig is UCI zwrt_router.syslog.
type SyslogConfig struct {
	SyslogLevel               *string        `json:"syslog_level"`
	KeyLogGetType             *string        `json:"keylog_get_type"`
	ZTEAfterSalesImprovSwitch *bool          `json:"zte_after_sales_improv_switch"`
	Extra                     map[string]any `json:"-"`
}

// WatchdogConfig is UCI zwrt_router.watchdog.
type WatchdogConfig struct {
	Enable    *bool          `json:"enable"`
	URL       *string        `json:"url"`
	PingTimes *int64         `json:"ping_times"`
	TimeGap   *int64         `json:"time_gap"`
	Extra     map[string]any `json:"-"`
}

// WatchdogSettings contains a complete watchdog update.
type WatchdogSettings struct {
	Enabled   bool   `json:"enabled"`
	URL       string `json:"url"`
	PingTimes uint32 `json:"ping_times"`
	TimeGap   uint32 `json:"time_gap"`
}

// CaptureStatus reports packet and modem log capture state.
type CaptureStatus struct {
	TcpdumpRunning  bool `json:"tcpdump_running"`
	ModemLogRunning bool `json:"modem_log_running"`
}

// LicenseCheck is the result of a tracing-tool license check.
type LicenseCheck struct {
	Result     *int64         `json:"result"`
	ExpireTime *string        `json:"expire_time"`
	Extra      map[string]any `json:"-"`
}

// TcpdumpInterface selects a packet-capture interface.
type TcpdumpInterface string

const (
	TcpdumpLAN         TcpdumpInterface = "lan"
	TcpdumpWANInternet TcpdumpInterface = "wan_internet"
	TcpdumpAny         TcpdumpInterface = "any"
)

func (i TcpdumpInterface) String() string { return string(i) }

// KeyLogType selects a key-log category.
type KeyLogType string

const (
	KeyLogAll      KeyLogType = "all"
	KeyLogUser     KeyLogType = "user"
	KeyLogSystem   KeyLogType = "system"
	KeyLogSecurity KeyLogType = "security"
)

func (k KeyLogType) String() string { return string(k) }

func (s *SyslogConfig) UnmarshalJSON(data []byte) error { return maintenanceDecodeJSON(data, s) }
func (s SyslogConfig) MarshalJSON() ([]byte, error)     { return maintenanceEncodeJSON(s) }
func (w *WatchdogConfig) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, w)
}
func (w WatchdogConfig) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(w) }
func (l *LicenseCheck) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, l)
}
func (l LicenseCheck) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(l) }

func (c *G5tsClient) diagnosticsFetch(ctx context.Context, path string) ([]byte, error) {
	cachePath := fmt.Sprintf("%s?_=%d", path, time.Now().UnixMilli())
	data, err := c.deviceHTTPFile(ctx, http.MethodGet, cachePath, nil, "")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %s: %w", path, err)
	}
	return data, nil
}

func (c *G5tsClient) diagnosticsFetchText(ctx context.Context, path string) (string, error) {
	data, err := c.diagnosticsFetch(ctx, path)
	if err != nil {
		return "", err
	}
	return strings.ToValidUTF8(string(data), "�"), nil
}

// DiagStartPing starts pinging target; read output with DiagPingLog.
func (c *G5tsClient) DiagStartPing(ctx context.Context, target string) error {
	return c.maintenanceSend(ctx, &RouterSetPingDiagnoseCommand{
		PingTarget: target, PingAction: "check",
	}, "failed to start ping")
}

// DiagClearPing deletes the ping output.
func (c *G5tsClient) DiagClearPing(ctx context.Context) error {
	return c.maintenanceSend(ctx, &RouterSetPingDiagnoseCommand{PingAction: "clear"}, "failed to clear ping log")
}

// DiagPingLog fetches ping output generated so far.
func (c *G5tsClient) DiagPingLog(ctx context.Context) (string, error) {
	return c.diagnosticsFetchText(ctx, diagnosticsPingLogPath)
}

// DiagStartTraceroute starts a traceroute; read output with DiagTracerouteLog.
func (c *G5tsClient) DiagStartTraceroute(ctx context.Context, target string) error {
	return c.maintenanceSend(ctx, &RouterSetTracerouteDiagnoseCommand{
		TracerouteTarget: target, TracerouteAction: "check",
	}, "failed to start traceroute")
}

// DiagClearTraceroute deletes traceroute output.
func (c *G5tsClient) DiagClearTraceroute(ctx context.Context) error {
	return c.maintenanceSend(ctx, &RouterSetTracerouteDiagnoseCommand{TracerouteAction: "clear"}, "failed to clear traceroute log")
}

// DiagTracerouteLog fetches traceroute output.
func (c *G5tsClient) DiagTracerouteLog(ctx context.Context) (string, error) {
	return c.diagnosticsFetchText(ctx, diagnosticsTracerouteLogPath)
}

// DiagSyslogConfig reads system and key log configuration.
func (c *G5tsClient) DiagSyslogConfig(ctx context.Context) (SyslogConfig, error) {
	var out SyslogConfig
	if err := c.maintenanceUCISection(ctx, "zwrt_router", "syslog", &out); err != nil {
		return out, err
	}
	return out, nil
}

// DiagSetSyslogLevel sets level to 1 (emergency), 4 (error), 5 (warning) or 6 (notice).
func (c *G5tsClient) DiagSetSyslogLevel(ctx context.Context, level string) error {
	return c.maintenanceSend(ctx, &RouterSetSyslogCommand{SyslogLevel: level}, "failed to set system log level")
}

// DiagKeyLog prepares and downloads one category of key log.
func (c *G5tsClient) DiagKeyLog(ctx context.Context, kind KeyLogType) (string, error) {
	if err := c.maintenanceCall(ctx, &RouterGetSyslogCommand{KeyLogType: maintenanceStringPointer(kind.String())}, nil); err != nil {
		return "", fmt.Errorf("failed to prepare key log: %w", err)
	}
	return c.diagnosticsFetchText(ctx, diagnosticsKeyLogTextPath)
}

// DiagClearKeyLog deletes key logs.
func (c *G5tsClient) DiagClearKeyLog(ctx context.Context) error {
	return c.maintenanceSend(ctx, &RouterGetSyslogCommand{ClearFilterKeyLog: maintenanceStringPointer("clear")}, "failed to clear key log")
}

// DiagDownloadKeyLogs packs key logs, waits up to 120 seconds, and returns
// the router-provided archive name and its contents.
func (c *G5tsClient) DiagDownloadKeyLogs(ctx context.Context) (string, []byte, error) {
	return c.diagDownloadKeyLogs(ctx, diagnosticsArchivePoll, diagnosticsArchiveTimeout)
}

func (c *G5tsClient) diagDownloadKeyLogs(ctx context.Context, poll, timeout time.Duration) (string, []byte, error) {
	if err := c.maintenanceCall(ctx, &RouterGetSyslogCommand{TarKeyLog: maintenanceStringPointer("tar")}, nil); err != nil {
		return "", nil, fmt.Errorf("failed to pack key logs: %w", err)
	}
	deadline := time.Now().Add(timeout)
	for {
		if err := diagnosticsSleep(ctx, poll); err != nil {
			return "", nil, err
		}
		status, err := c.diagnosticsRouterStatus(ctx)
		if err != nil {
			return "", nil, err
		}
		if status["tar_keylog_result"] == "complete" {
			name := status["tar_keylog_name"]
			if name == "" {
				return "", nil, fmt.Errorf("router did not report the key log archive name")
			}
			if strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
				return "", nil, fmt.Errorf("unexpected key log archive name %q", name)
			}
			data, err := c.diagnosticsFetch(ctx, diagnosticsKeyLogDirectory+name)
			if err != nil {
				return "", nil, err
			}
			return name, data, nil
		}
		if time.Now().After(deadline) || time.Now().Equal(deadline) {
			return "", nil, fmt.Errorf("timed out waiting for the key log archive")
		}
	}
}

// DiagSetAfterSalesLog switches log collection for after-sales support.
func (c *G5tsClient) DiagSetAfterSalesLog(ctx context.Context, enabled bool) error {
	return c.maintenanceSend(ctx, &RouterAfterSalesSaveLogCommand{Enable: enabled}, "failed to switch after-sales logging")
}

// DiagWatchdog reads link watchdog settings.
func (c *G5tsClient) DiagWatchdog(ctx context.Context) (WatchdogConfig, error) {
	var out WatchdogConfig
	if err := c.maintenanceUCISection(ctx, "zwrt_router", "watchdog", &out); err != nil {
		return out, err
	}
	return out, nil
}

// DiagSetWatchdog applies watchdog settings. Enabling waits 10 seconds and
// verifies the setting remained enabled, like the web UI.
func (c *G5tsClient) DiagSetWatchdog(ctx context.Context, settings WatchdogSettings) error {
	return c.diagSetWatchdog(ctx, settings, diagnosticsWatchdogDelay)
}

func (c *G5tsClient) diagSetWatchdog(ctx context.Context, settings WatchdogSettings, verifyDelay time.Duration) error {
	command := &RouterSetWatchdogCommand{Enable: settings.Enabled}
	if settings.Enabled {
		command.URL = &settings.URL
		command.PingTimes = &settings.PingTimes
		command.TimeGap = &settings.TimeGap
	}
	if err := c.maintenanceCall(ctx, command, nil); err != nil {
		return fmt.Errorf("failed to set watchdog: %w", err)
	}
	if settings.Enabled {
		if err := diagnosticsSleep(ctx, verifyDelay); err != nil {
			return err
		}
		current, err := c.DiagWatchdog(ctx)
		if err != nil {
			return err
		}
		if !maintenanceBool(current.Enable) {
			return fmt.Errorf("router did not enable the watchdog")
		}
	}
	return nil
}

// DiagCaptureStatus reports packet and modem log capture state.
func (c *G5tsClient) DiagCaptureStatus(ctx context.Context) (CaptureStatus, error) {
	status, err := c.diagnosticsRouterStatus(ctx)
	if err != nil {
		return CaptureStatus{}, err
	}
	return CaptureStatus{
		TcpdumpRunning: status["tcpdump_running"] == "1", ModemLogRunning: status["modem_log_running"] == "1",
	}, nil
}

// DiagSetModemLog starts or stops modem log capture.
func (c *G5tsClient) DiagSetModemLog(ctx context.Context, running bool) error {
	return c.maintenanceSend(ctx, &RouterWebUICatchModemLogCommand{Action: deviceBoolInt(running)}, "failed to switch modem log capture")
}

// DiagStartTcpdump starts packet capture. The web UI accepts sizes 128 through 1500.
func (c *G5tsClient) DiagStartTcpdump(ctx context.Context, networkInterface TcpdumpInterface, size uint32) error {
	return c.maintenanceSend(ctx, &RouterWebUICatchTcpdumpCommand{
		Action: 1, IfName: maintenanceStringPointer(networkInterface.String()), Size: &size,
	}, "failed to start packet capture")
}

// DiagStopTcpdump stops packet capture.
func (c *G5tsClient) DiagStopTcpdump(ctx context.Context) error {
	return c.maintenanceSend(ctx, &RouterWebUICatchTcpdumpCommand{Action: 0}, "failed to stop packet capture")
}

// DiagCheckLicenseKey checks a tracing-tool license key.
func (c *G5tsClient) DiagCheckLicenseKey(ctx context.Context, key string) (LicenseCheck, error) {
	var out LicenseCheck
	if err := c.maintenanceCall(ctx, &RouterWebUICatchLogCheckKeyCommand{KeyValue: key}, &out); err != nil {
		return out, fmt.Errorf("failed to check license key: %w", err)
	}
	return out, nil
}

func (c *G5tsClient) diagnosticsRouterStatus(ctx context.Context) (map[string]string, error) {
	raw, err := c.raw(ctx, "zwrt_router.api", "router_get_status", &GetRouterStatusCommand{})
	if err != nil {
		return nil, err
	}
	values, err := decodeMap(raw)
	if err != nil {
		return nil, fmt.Errorf("failed to parse router status: %w", err)
	}
	out := make(map[string]string)
	for _, key := range []string{"tar_keylog_result", "tar_keylog_name", "tcpdump_running", "modem_log_running"} {
		if value, exists := values[key]; exists && value != nil {
			out[key] = stringValue(value)
		}
	}
	return out, nil
}

func diagnosticsSleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func maintenanceStringPointer(value string) *string { return &value }
