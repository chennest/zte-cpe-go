package g5ts

// VoIP and voice-mode requests. Supplementary-service booleans use numeric
// 0/1, unlike WLAN's string 0/1 representation.

type VoIPGetRegStatusCommand struct {
	SourceModule string `json:"source_module"`
}

func NewVoIPGetRegStatusCommand() *VoIPGetRegStatusCommand {
	return &VoIPGetRegStatusCommand{SourceModule: expandedRPCModuleName}
}
func (*VoIPGetRegStatusCommand) Module() string      { return "zwrt_voip_api" }
func (*VoIPGetRegStatusCommand) Method() string      { return "voip_get_reg_status" }
func (*VoIPGetRegStatusCommand) Authenticated() bool { return true }

type VoIPGetSIPAccountCommand struct {
	SourceModule string `json:"source_module"`
}

func NewVoIPGetSIPAccountCommand() *VoIPGetSIPAccountCommand {
	return &VoIPGetSIPAccountCommand{SourceModule: expandedRPCModuleName}
}
func (*VoIPGetSIPAccountCommand) Module() string      { return "zwrt_voip_api" }
func (*VoIPGetSIPAccountCommand) Method() string      { return "voip_get_sip_account" }
func (*VoIPGetSIPAccountCommand) Authenticated() bool { return true }

type VoIPSetSIPAccountCommand struct {
	SourceModule       string `json:"source_module"`
	DisplayName        string `json:"display_name"`
	UserName           string `json:"user_name"`
	AuthorizedUserName string `json:"authorized_user_name"`
	AuthorizedPassword string `json:"authorized_password"`
}

func (*VoIPSetSIPAccountCommand) Module() string      { return "zwrt_voip_api" }
func (*VoIPSetSIPAccountCommand) Method() string      { return "voip_set_sip_account" }
func (*VoIPSetSIPAccountCommand) Authenticated() bool { return true }

type VoIPSetSIPServerCommand struct {
	SourceModule          string  `json:"source_module"`
	RegisterServerAddress string  `json:"register_server_address"`
	RegisterServerPort    uint32  `json:"register_server_port"`
	ProxyServerAddress    string  `json:"proxy_server_address"`
	ProxyServerPort       uint32  `json:"proxy_server_port"`
	OutboundMode          bool    `json:"outbound_mode" g5ts:"boolint"`
	OutboundServerAddress *string `json:"outbound_server_address,omitempty"`
	OutboundServerPort    *uint32 `json:"outbound_server_port,omitempty"`
}

func (*VoIPSetSIPServerCommand) Module() string                { return "zwrt_voip_api" }
func (*VoIPSetSIPServerCommand) Method() string                { return "voip_set_sip_server" }
func (*VoIPSetSIPServerCommand) Authenticated() bool           { return true }
func (c VoIPSetSIPServerCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type VoIPSetSupplementaryServiceCommand struct {
	SourceModule               string `json:"source_module"`
	CallWaitingEnable          bool   `json:"call_waiting_enable" g5ts:"boolint"`
	CallHoldEnable             bool   `json:"call_hold_enable" g5ts:"boolint"`
	CallConferenceEnable       bool   `json:"call_conference_enable" g5ts:"boolint"`
	CallFwdUnconditionalEnable bool   `json:"call_fwd_unconditional_enable" g5ts:"boolint"`
	CallFwdUnconditionalNumber string `json:"call_fwd_unconditional_number"`
	CallFwdBusyEnable          bool   `json:"call_fwd_busy_enable" g5ts:"boolint"`
	CallFwdBusyNumber          string `json:"call_fwd_busy_number"`
	CallFwdNoAnswerEnable      bool   `json:"call_fwd_no_answer_enable" g5ts:"boolint"`
	CallFwdNoAnswerNumber      string `json:"call_fwd_no_answer_number"`
}

func (*VoIPSetSupplementaryServiceCommand) Module() string      { return "zwrt_voip_api" }
func (*VoIPSetSupplementaryServiceCommand) Method() string      { return "voip_set_supplementary_service" }
func (*VoIPSetSupplementaryServiceCommand) Authenticated() bool { return true }
func (c VoIPSetSupplementaryServiceCommand) MarshalJSON() ([]byte, error) {
	return marshalPortObject(c)
}

type SetVoiceWorkTypeCommand struct {
	VoiceWorkType string `json:"voice_work_type"`
	SourceModule  string `json:"source_module"`
}

func (*SetVoiceWorkTypeCommand) Module() string      { return "zwrt_voice" }
func (*SetVoiceWorkTypeCommand) Method() string      { return "set_voice_work_type" }
func (*SetVoiceWorkTypeCommand) Authenticated() bool { return true }

type VoiceDebugVoiceSetCommand struct {
	DebugSetVoice bool `json:"debug_set_voice" g5ts:"boolint"`
}

func (*VoiceDebugVoiceSetCommand) Module() string                { return "zwrt_voice" }
func (*VoiceDebugVoiceSetCommand) Method() string                { return "voice_debug_voice_set" }
func (*VoiceDebugVoiceSetCommand) Authenticated() bool           { return true }
func (c VoiceDebugVoiceSetCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }
