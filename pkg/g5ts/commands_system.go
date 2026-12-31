package g5ts

import "encoding/json"

// GetACSInfoCommand reads TR-069 ACS settings.
type GetACSInfoCommand struct {
	ModuleName string `json:"moduleName"`
}

func NewGetACSInfoCommand() *GetACSInfoCommand { return &GetACSInfoCommand{ModuleName: "web"} }
func (*GetACSInfoCommand) Module() string      { return "zwrt_tr069.api" }
func (*GetACSInfoCommand) Method() string      { return "get_acsinfo" }
func (*GetACSInfoCommand) Authenticated() bool { return true }

// ACSInfoChangeCommand changes TR-069 ACS settings. Password fields must be
// encrypted; SetTR069ACS performs this conversion for callers.
type ACSInfoChangeCommand struct {
	ModuleName                string  `json:"moduleName"`
	EnableCWMP                bool    `json:"EnableCWMP"`
	ServerURL                 string  `json:"ServerURL"`
	ServerUsername            string  `json:"ServerUsername"`
	ServerPassword            string  `json:"ServerPassword"`
	ConnectionRequestUsername string  `json:"ConnectionRequestUname"`
	ConnectionRequestPassword string  `json:"ConnectionRequestPassword"`
	ConnectionRequestPort     uint32  `json:"ConnectionRequestPort"`
	PeriodicInformEnable      bool    `json:"PeriodicInformEnable"`
	PeriodicInformInterval    *uint64 `json:"PeriodicInformInterval,omitempty"`
}

func (*ACSInfoChangeCommand) Module() string      { return "zwrt_tr069.api" }
func (*ACSInfoChangeCommand) Method() string      { return "acsinfo_change" }
func (*ACSInfoChangeCommand) Authenticated() bool { return true }
func (c ACSInfoChangeCommand) MarshalJSON() ([]byte, error) {
	out := map[string]any{
		"moduleName": c.ModuleName, "EnableCWMP": deviceBoolInt(c.EnableCWMP),
		"ServerURL": c.ServerURL, "ServerUsername": c.ServerUsername,
		"ServerPassword": c.ServerPassword, "ConnectionRequestUname": c.ConnectionRequestUsername,
		"ConnectionRequestPassword": c.ConnectionRequestPassword,
		"ConnectionRequestPort":     c.ConnectionRequestPort,
		"PeriodicInformEnable":      deviceBoolInt(c.PeriodicInformEnable),
	}
	if c.PeriodicInformInterval != nil {
		out["PeriodicInformInterval"] = *c.PeriodicInformInterval
	}
	return json.Marshal(out)
}

// SleepParameterGetCommand reads the Wi-Fi sleep schedule.
type SleepParameterGetCommand struct{}

func (*SleepParameterGetCommand) Module() string      { return "zwrt_sleep.parameter" }
func (*SleepParameterGetCommand) Method() string      { return "get" }
func (*SleepParameterGetCommand) Authenticated() bool { return true }

// SleepSwitchArgs contains switches serialized as "0" or "1".
type SleepSwitchArgs struct {
	Wakeup bool `json:"wakeup"`
	Sleep  bool `json:"sleep"`
}

func (s SleepSwitchArgs) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{
		"wakeup": deviceBoolString(s.Wakeup), "sleep": deviceBoolString(s.Sleep),
	})
}

// SleepTimeArgs contains HH:MM wake-up and sleep times.
type SleepTimeArgs struct {
	Wakeup string `json:"wakeup"`
	Sleep  string `json:"sleep"`
}

// SleepParameterSetCommand changes the Wi-Fi sleep schedule.
type SleepParameterSetCommand struct {
	Switch SleepSwitchArgs `json:"switch"`
	Time   *SleepTimeArgs  `json:"time,omitempty"`
}

func (*SleepParameterSetCommand) Module() string      { return "zwrt_sleep.parameter" }
func (*SleepParameterSetCommand) Method() string      { return "set" }
func (*SleepParameterSetCommand) Authenticated() bool { return true }

// AppInstallCommand installs an already uploaded app package.
type AppInstallCommand struct {
	File string `json:"file"`
}

func NewAppInstallCommand() *AppInstallCommand { return &AppInstallCommand{File: "plugin.ipk"} }
func (*AppInstallCommand) Module() string      { return "zwrt_appmanage" }
func (*AppInstallCommand) Method() string      { return "install" }
func (*AppInstallCommand) Authenticated() bool { return true }

// AppListInstalledCommand lists installed app packages.
type AppListInstalledCommand struct{}

func (*AppListInstalledCommand) Module() string      { return "zwrt_appmanage" }
func (*AppListInstalledCommand) Method() string      { return "list_installed" }
func (*AppListInstalledCommand) Authenticated() bool { return true }

// AppRemoveCommand removes an app package.
type AppRemoveCommand struct {
	File string `json:"file"`
}

func (*AppRemoveCommand) Module() string      { return "zwrt_appmanage" }
func (*AppRemoveCommand) Method() string      { return "remove" }
func (*AppRemoveCommand) Authenticated() bool { return true }

// SalesRegChangeCommand controls sales registration.
type SalesRegChangeCommand struct {
	ModuleName string `json:"moduleName"`
	Enable     bool   `json:"enable"`
}

func (*SalesRegChangeCommand) Module() string      { return "zwrt_salesreg.api" }
func (*SalesRegChangeCommand) Method() string      { return "salesreg_change" }
func (*SalesRegChangeCommand) Authenticated() bool { return true }
func (c SalesRegChangeCommand) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"moduleName": c.ModuleName, "enable": deviceBoolInt(c.Enable)})
}

// UserImprovCommand controls usage statistics collection.
type UserImprovCommand struct {
	Enable bool `json:"enable"`
}

func (*UserImprovCommand) Module() string      { return "zwrt_tr098db.api" }
func (*UserImprovCommand) Method() string      { return "user_improv" }
func (*UserImprovCommand) Authenticated() bool { return true }
func (c UserImprovCommand) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]int{"enable": deviceBoolInt(c.Enable)})
}

func deviceBoolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
