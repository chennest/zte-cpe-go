package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
)

// ACSInfo contains TR-069 settings returned by get_acsinfo. After TR069ACSInfo,
// password fields contain decrypted plaintext.
type ACSInfo struct {
	EnableCWMP                *bool          `json:"EnableCWMP"`
	ServerURL                 *string        `json:"ServerURL"`
	ServerUsername            *string        `json:"ServerUsername"`
	ServerPassword            *string        `json:"ServerPassword"`
	ConnectionRequestURL      *string        `json:"ConnectionRequestURL"`
	ConnectionRequestUsername *string        `json:"ConnectionRequestUname"`
	ConnectionRequestPassword *string        `json:"ConnectionRequestPassword"`
	ConnectionRequestPort     *uint64        `json:"ConnectionRequestPort"`
	PeriodicInformEnable      *bool          `json:"PeriodicInformEnable"`
	PeriodicInformInterval    *uint64        `json:"PeriodicInformInterval"`
	Extra                     map[string]any `json:"-"`
}

// ACSSettings contains values for acsinfo_change with plaintext passwords.
type ACSSettings struct {
	EnableCWMP                bool
	ServerURL                 string
	ServerUsername            string
	ServerPassword            string
	ConnectionRequestUsername string
	ConnectionRequestPassword string
	ConnectionRequestPort     uint32
	PeriodicInformEnable      bool
	PeriodicInformInterval    uint64
}

// Settings converts optional router values into a complete update request.
func (a ACSInfo) Settings() ACSSettings {
	out := ACSSettings{
		EnableCWMP:                maintenanceBool(a.EnableCWMP),
		ServerURL:                 maintenanceString(a.ServerURL),
		ServerUsername:            maintenanceString(a.ServerUsername),
		ServerPassword:            maintenanceString(a.ServerPassword),
		ConnectionRequestUsername: maintenanceString(a.ConnectionRequestUsername),
		ConnectionRequestPassword: maintenanceString(a.ConnectionRequestPassword),
		PeriodicInformEnable:      maintenanceBool(a.PeriodicInformEnable),
		PeriodicInformInterval:    maintenanceUint(a.PeriodicInformInterval),
	}
	if a.ConnectionRequestPort != nil && *a.ConnectionRequestPort <= math.MaxUint32 {
		out.ConnectionRequestPort = uint32(*a.ConnectionRequestPort)
	}
	return out
}

// TR069Switch is UCI zwrt_tr069.Switch.
type TR069Switch struct {
	UserImprov *bool          `json:"user_improv"`
	Extra      map[string]any `json:"-"`
}

// SleepSwitches contains the two sleep schedule switches.
type SleepSwitches struct {
	Sleep  *bool `json:"sleep"`
	Wakeup *bool `json:"wakeup"`
}

// SleepTimes contains HH:MM values; empty strings mean never set.
type SleepTimes struct {
	Sleep  *string `json:"sleep"`
	Wakeup *string `json:"wakeup"`
}

// SleepParameters is returned by zwrt_sleep.parameter.get.
type SleepParameters struct {
	Switch SleepSwitches  `json:"switch"`
	Time   SleepTimes     `json:"time"`
	Extra  map[string]any `json:"-"`
}

// Enabled reports the schedule switch used by the web UI.
func (p SleepParameters) Enabled() bool { return maintenanceBool(p.Switch.Wakeup) }

// SleepSchedule selects wake-up and sleep times. Nil disables the schedule.
type SleepSchedule struct {
	Wakeup string
	Sleep  string
}

// ThermalPolicy is returned by zwrt_bsp.thermal.get_policy.
type ThermalPolicy struct {
	CurrentPolicy *int64         `json:"current_policy"`
	Extra         map[string]any `json:"-"`
}

// Enabled reports whether thermal control is enabled. As in the web UI, an
// absent policy is treated as enabled and only policy 0 disables it.
func (p ThermalPolicy) Enabled() bool {
	return p.CurrentPolicy == nil || *p.CurrentPolicy != 0
}

// NFCInfo is UCI zwrt_zte_nfc.nfc_info.
type NFCInfo struct {
	Switch *bool          `json:"switch"`
	Flag   *string        `json:"flag"`
	Extra  map[string]any `json:"-"`
}

// InstalledApps is returned by zwrt_appmanage.list_installed. The entry shape
// is firmware-specific, so entries remain arbitrary JSON values.
type InstalledApps struct {
	ListInstalled []any          `json:"list_installed"`
	Extra         map[string]any `json:"-"`
}

func (a *ACSInfo) UnmarshalJSON(data []byte) error { return maintenanceDecodeJSON(data, a) }
func (a ACSInfo) MarshalJSON() ([]byte, error)     { return maintenanceEncodeJSON(a) }
func (t *TR069Switch) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, t)
}
func (t TR069Switch) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(t) }
func (s *SleepSwitches) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, s)
}
func (s SleepSwitches) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(s) }
func (s *SleepTimes) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, s)
}
func (s SleepTimes) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(s) }
func (s *SleepParameters) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, s)
}
func (s SleepParameters) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(s) }
func (t *ThermalPolicy) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, t)
}
func (t ThermalPolicy) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(t) }
func (n *NFCInfo) UnmarshalJSON(data []byte) error   { return maintenanceDecodeJSON(data, n) }
func (n NFCInfo) MarshalJSON() ([]byte, error)       { return maintenanceEncodeJSON(n) }
func (a *InstalledApps) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, a)
}
func (a InstalledApps) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(a) }

// TR069ACSInfo reads TR-069 settings and decrypts both passwords.
func (c *G5tsClient) TR069ACSInfo(ctx context.Context) (ACSInfo, error) {
	var out ACSInfo
	if err := c.maintenanceCall(ctx, NewGetACSInfoCommand(), &out); err != nil {
		return out, fmt.Errorf("failed to get TR-069 settings: %w", err)
	}
	for _, field := range []**string{&out.ServerPassword, &out.ConnectionRequestPassword} {
		if *field == nil {
			continue
		}
		plain, err := c.decrypt(**field)
		if err != nil {
			return out, fmt.Errorf("failed to decrypt TR-069 password: %w", err)
		}
		*field = &plain
	}
	return out, nil
}

// SetTR069ACS writes TR-069 settings, encrypting passwords before transport.
func (c *G5tsClient) SetTR069ACS(ctx context.Context, settings ACSSettings) error {
	serverPassword, err := c.encrypt(settings.ServerPassword)
	if err != nil {
		return err
	}
	requestPassword, err := c.encrypt(settings.ConnectionRequestPassword)
	if err != nil {
		return err
	}
	command := &ACSInfoChangeCommand{
		ModuleName: "web", EnableCWMP: settings.EnableCWMP,
		ServerURL: settings.ServerURL, ServerUsername: settings.ServerUsername,
		ServerPassword: serverPassword, ConnectionRequestUsername: settings.ConnectionRequestUsername,
		ConnectionRequestPassword: requestPassword, ConnectionRequestPort: settings.ConnectionRequestPort,
		PeriodicInformEnable: settings.PeriodicInformEnable,
	}
	if settings.PeriodicInformEnable {
		interval := settings.PeriodicInformInterval
		command.PeriodicInformInterval = &interval
	}
	if err := c.maintenanceCall(ctx, command, nil); err != nil {
		return fmt.Errorf("failed to set TR-069 settings: %w", err)
	}
	return nil
}

// TR069Switch reads usage statistics (telemetry) settings.
func (c *G5tsClient) TR069Switch(ctx context.Context) (TR069Switch, error) {
	var out TR069Switch
	if err := c.maintenanceUCISection(ctx, "zwrt_tr069", "Switch", &out); err != nil {
		return out, fmt.Errorf("failed to read TR-069 switch: %w", err)
	}
	return out, nil
}

// SetUserImprov switches the usage statistics program.
func (c *G5tsClient) SetUserImprov(ctx context.Context, enabled bool) error {
	return c.maintenanceSend(ctx, &UserImprovCommand{Enable: enabled}, "failed to set user improvement program")
}

// SleepParameters reads the Wi-Fi sleep schedule.
func (c *G5tsClient) SleepParameters(ctx context.Context) (SleepParameters, error) {
	var out SleepParameters
	if err := c.maintenanceCall(ctx, &SleepParameterGetCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get sleep schedule: %w", err)
	}
	return out, nil
}

// SetSleepParameters enables the schedule with HH:MM times, or disables it
// when schedule is nil. Enabling it in the web UI requires a synchronized clock.
func (c *G5tsClient) SetSleepParameters(ctx context.Context, schedule *SleepSchedule) error {
	enabled := schedule != nil
	command := &SleepParameterSetCommand{
		Switch: SleepSwitchArgs{Wakeup: enabled, Sleep: enabled},
	}
	if schedule != nil {
		command.Time = &SleepTimeArgs{Wakeup: schedule.Wakeup, Sleep: schedule.Sleep}
	}
	if err := c.maintenanceCall(ctx, command, nil); err != nil {
		return fmt.Errorf("failed to set sleep schedule: %w", err)
	}
	return nil
}

// ThermalPolicy reads the thermal policy.
func (c *G5tsClient) ThermalPolicy(ctx context.Context) (ThermalPolicy, error) {
	var out ThermalPolicy
	if err := c.maintenanceCall(ctx, &GetThermalPolicyCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get thermal policy: %w", err)
	}
	return out, nil
}

// SetThermalControl enables or disables thermal policy 19.
func (c *G5tsClient) SetThermalControl(ctx context.Context, enabled bool) error {
	action := 0
	if enabled {
		action = 1
	}
	return c.maintenanceSend(ctx, &SetThermalPolicyCommand{Name: 19, Action: action}, "failed to set thermal policy")
}

// NFCInfo reads NFC settings.
func (c *G5tsClient) NFCInfo(ctx context.Context) (NFCInfo, error) {
	var out NFCInfo
	if err := c.maintenanceUCISection(ctx, "zwrt_zte_nfc", "nfc_info", &out); err != nil {
		return out, fmt.Errorf("failed to read NFC info: %w", err)
	}
	return out, nil
}

// InstalledApps lists installed application packages.
func (c *G5tsClient) InstalledApps(ctx context.Context) (InstalledApps, error) {
	var out InstalledApps
	if err := c.maintenanceCall(ctx, &AppListInstalledCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to list installed apps: %w", err)
	}
	return out, nil
}

// InstallApp installs a package already uploaded to the router.
func (c *G5tsClient) InstallApp(ctx context.Context, file string) error {
	return c.maintenanceSend(ctx, &AppInstallCommand{File: file}, "failed to install app")
}

// RemoveApp removes an installed application package.
func (c *G5tsClient) RemoveApp(ctx context.Context, file string) error {
	return c.maintenanceSend(ctx, &AppRemoveCommand{File: file}, "failed to remove app")
}

// SetSalesRegister switches sales registration.
func (c *G5tsClient) SetSalesRegister(ctx context.Context, enabled bool) error {
	return c.maintenanceSend(ctx, &SalesRegChangeCommand{ModuleName: "web", Enable: enabled}, "failed to set sales registration")
}

func maintenanceBool(value *bool) bool {
	return value != nil && *value
}

func maintenanceString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func maintenanceUint(value *uint64) uint64 {
	if value == nil {
		return 0
	}
	return *value
}

// Ensure command-specific custom marshalers continue to honor json.Marshaler
// when embedded in the generic RPC command envelope.
var _ json.Marshaler = SleepSwitchArgs{}
