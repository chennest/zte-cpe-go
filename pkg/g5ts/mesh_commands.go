package g5ts

// Mesh-node control and LED night-mode requests.

type MeshRebootCommand struct {
	TargetAddr string `json:"targetAddr"`
}

func (*MeshRebootCommand) Module() string      { return "zwrt_ripc.msg" }
func (*MeshRebootCommand) Method() string      { return "zte_ripc_mesh_reboot" }
func (*MeshRebootCommand) Authenticated() bool { return true }

type MeshResetCommand struct {
	IsTest     bool   `json:"isTest"`
	TargetAddr string `json:"targetAddr"`
}

func (*MeshResetCommand) Module() string      { return "zwrt_ripc.msg" }
func (*MeshResetCommand) Method() string      { return "zte_ripc_mesh_reset" }
func (*MeshResetCommand) Authenticated() bool { return true }

type GetNightModeStateCommand struct{}

func (*GetNightModeStateCommand) Module() string      { return "zwrt_led" }
func (*GetNightModeStateCommand) Method() string      { return "get_nightmode_state" }
func (*GetNightModeStateCommand) Authenticated() bool { return true }

type SetNightModeStateCommand struct {
	Enabled   bool    `json:"switch" g5ts:"boolstr"`
	StartTime *string `json:"starttime,omitempty"`
	EndTime   *string `json:"endtime,omitempty"`
}

func (*SetNightModeStateCommand) Module() string                { return "zwrt_led" }
func (*SetNightModeStateCommand) Method() string                { return "set_nightmode_state" }
func (*SetNightModeStateCommand) Authenticated() bool           { return true }
func (c SetNightModeStateCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type GetLEDMeshSettingsCommand struct{}

func (*GetLEDMeshSettingsCommand) Module() string      { return "zwrt_led" }
func (*GetLEDMeshSettingsCommand) Method() string      { return "get_led_mesh_settings" }
func (*GetLEDMeshSettingsCommand) Authenticated() bool { return true }

type LEDMeshChangeAgentNightModeCommand struct {
	AgentInfo string `json:"agent_info"`
}

func (*LEDMeshChangeAgentNightModeCommand) Module() string { return "zwrt_led" }
func (*LEDMeshChangeAgentNightModeCommand) Method() string {
	return "led_mesh_webui_change_agent_nightmode"
}
func (*LEDMeshChangeAgentNightModeCommand) Authenticated() bool { return true }
