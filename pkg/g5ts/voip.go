package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
)

type VoIPRegStatus struct {
	RegStatus *string                    `json:"reg_status"`
	Extra     map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *VoIPRegStatus) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v VoIPRegStatus) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type VoIPSIPAccount struct {
	DisplayName        *string                    `json:"display_name"`
	UserName           *string                    `json:"user_name"`
	AuthorizedUserName *string                    `json:"authorized_user_name"`
	AuthorizedPassword *string                    `json:"authorized_password"`
	Extra              map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *VoIPSIPAccount) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v VoIPSIPAccount) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type VoIPConfig struct {
	VoIPRegistrationServer         *string                    `json:"voip_registration_server"`
	VoIPRegistrationServerPort     *uint64                    `json:"voip_registration_server_port"`
	VoIPProxyServer                *string                    `json:"voip_proxy_server"`
	VoIPProxyServerPort            *uint64                    `json:"voip_proxy_server_port"`
	VoIPOutboundProxyEnable        *bool                      `json:"voip_outbound_proxy_enable"`
	VoIPOutboundProxy              *string                    `json:"voip_outbound_proxy"`
	VoIPOutboundProxyPort          *uint64                    `json:"voip_outbound_proxy_port"`
	VoIPCallWaitingEnable          *bool                      `json:"voip_call_waiting_enable"`
	VoIPCallHoldEnable             *bool                      `json:"voip_call_hold_enable"`
	VoIPThreeWayTalkingEnable      *bool                      `json:"voip_three_way_talking_enable"`
	VoIPCallFwdUnconditionalEnable *bool                      `json:"voip_call_fwd_unconditional_enable"`
	VoIPCallFwdUnconditionalNumber *string                    `json:"voip_call_fwd_unconditional_number"`
	VoIPCallFwdBusyEnable          *bool                      `json:"voip_call_fwd_busy_enable"`
	VoIPCallFwdBusyNumber          *string                    `json:"voip_call_fwd_busy_number"`
	VoIPCallFwdNoAnswerEnable      *bool                      `json:"voip_call_fwd_no_answer_enable"`
	VoIPCallFwdNoAnswerNumber      *string                    `json:"voip_call_fwd_no_answer_number"`
	Extra                          map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *VoIPConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v VoIPConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type VoiceConfig struct {
	VoiceWorkType         *string                    `json:"voice_work_type"`
	ZTEVoiceDebugVoiceSet *bool                      `json:"zte_voice_debug_voice_set"`
	VoiceDebugSetVoice    *bool                      `json:"voice_debug_set_voice"`
	Extra                 map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *VoiceConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v VoiceConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }
func (v *VoiceConfig) DebugVoiceEnabled() *bool {
	if v.ZTEVoiceDebugVoiceSet != nil {
		return portPtr(*v.ZTEVoiceDebugVoiceSet)
	}
	if v.VoiceDebugSetVoice != nil {
		return portPtr(*v.VoiceDebugSetVoice)
	}
	return nil
}

type VoIPServerSettings struct {
	RegistrationServer     string `json:"registration_server"`
	RegistrationServerPort uint32 `json:"registration_server_port"`
	ProxyServer            string `json:"proxy_server"`
	ProxyServerPort        uint32 `json:"proxy_server_port"`
	OutboundProxyEnable    bool   `json:"outbound_proxy_enable"`
	OutboundProxy          string `json:"outbound_proxy"`
	OutboundProxyPort      uint32 `json:"outbound_proxy_port"`
}
type VoIPSupplementaryService struct {
	CallWaiting                bool   `json:"call_waiting"`
	CallHold                   bool   `json:"call_hold"`
	ThreeWayCalling            bool   `json:"three_way_calling"`
	ForwardUnconditional       bool   `json:"forward_unconditional"`
	ForwardUnconditionalNumber string `json:"forward_unconditional_number"`
	ForwardBusy                bool   `json:"forward_busy"`
	ForwardBusyNumber          string `json:"forward_busy_number"`
	ForwardNoAnswer            bool   `json:"forward_no_answer"`
	ForwardNoAnswerNumber      string `json:"forward_no_answer_number"`
}

func voipPort(value *uint64) uint32 {
	if value == nil || *value > uint64(^uint32(0)) {
		return 0
	}
	return uint32(*value)
}
func (v *VoIPConfig) ServerSettings() VoIPServerSettings {
	return VoIPServerSettings{
		RegistrationServer: portStringOrEmpty(v.VoIPRegistrationServer), RegistrationServerPort: voipPort(v.VoIPRegistrationServerPort),
		ProxyServer: portStringOrEmpty(v.VoIPProxyServer), ProxyServerPort: voipPort(v.VoIPProxyServerPort),
		OutboundProxyEnable: portBoolOr(v.VoIPOutboundProxyEnable, false), OutboundProxy: portStringOrEmpty(v.VoIPOutboundProxy), OutboundProxyPort: voipPort(v.VoIPOutboundProxyPort),
	}
}
func (v *VoIPConfig) SupplementaryService() VoIPSupplementaryService {
	return VoIPSupplementaryService{
		CallWaiting: portBoolOr(v.VoIPCallWaitingEnable, false), CallHold: portBoolOr(v.VoIPCallHoldEnable, false), ThreeWayCalling: portBoolOr(v.VoIPThreeWayTalkingEnable, false),
		ForwardUnconditional: portBoolOr(v.VoIPCallFwdUnconditionalEnable, false), ForwardUnconditionalNumber: portStringOrEmpty(v.VoIPCallFwdUnconditionalNumber),
		ForwardBusy: portBoolOr(v.VoIPCallFwdBusyEnable, false), ForwardBusyNumber: portStringOrEmpty(v.VoIPCallFwdBusyNumber),
		ForwardNoAnswer: portBoolOr(v.VoIPCallFwdNoAnswerEnable, false), ForwardNoAnswerNumber: portStringOrEmpty(v.VoIPCallFwdNoAnswerNumber),
	}
}
func (c *G5tsClient) uciSection(ctx context.Context, config, section string, out any) error {
	var raw json.RawMessage
	if err := c.call(ctx, "uci", "get", &UciGetCommand{Config: config, Section: portPtr(section)}, &raw); err != nil {
		return err
	}
	var wrapper struct {
		Values json.RawMessage `json:"values"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return err
	}
	if wrapper.Values == nil {
		return fmt.Errorf("UCI %s.%s has no values", config, section)
	}
	return json.Unmarshal(wrapper.Values, out)
}
func (c *G5tsClient) VoIPRegStatus(ctx context.Context) (VoIPRegStatus, error) {
	var out VoIPRegStatus
	if err := callPortCommand(ctx, c, NewVoIPGetRegStatusCommand(), &out); err != nil {
		return out, fmt.Errorf("failed to get VoIP registration status: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) VoIPSIPAccount(ctx context.Context) (VoIPSIPAccount, error) {
	var out VoIPSIPAccount
	if err := callPortCommand(ctx, c, NewVoIPGetSIPAccountCommand(), &out); err != nil {
		return out, fmt.Errorf("failed to get SIP account: %w", err)
	}
	if out.AuthorizedPassword != nil {
		plain, err := c.decrypt(*out.AuthorizedPassword)
		if err != nil {
			return out, fmt.Errorf("failed to decrypt SIP password: %w", err)
		}
		out.AuthorizedPassword = portPtr(plain)
	}
	return out, nil
}
func (c *G5tsClient) SetVoIPSIPAccount(ctx context.Context, displayName, userName, authorizedUserName, authorizedPassword string) error {
	password, err := c.encrypt(authorizedPassword)
	if err != nil {
		return err
	}
	command := &VoIPSetSIPAccountCommand{SourceModule: expandedRPCModuleName, DisplayName: displayName, UserName: userName, AuthorizedUserName: authorizedUserName, AuthorizedPassword: password}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to set SIP account: %w", err)
	}
	return nil
}
func (c *G5tsClient) VoIPConfig(ctx context.Context) (VoIPConfig, error) {
	var out VoIPConfig
	if err := c.uciSection(ctx, "zwrt_voip", "config", &out); err != nil {
		return out, fmt.Errorf("failed to read VoIP config: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) SetVoIPServer(ctx context.Context, settings VoIPServerSettings) error {
	command := &VoIPSetSIPServerCommand{
		SourceModule: expandedRPCModuleName, RegisterServerAddress: settings.RegistrationServer, RegisterServerPort: settings.RegistrationServerPort,
		ProxyServerAddress: settings.ProxyServer, ProxyServerPort: settings.ProxyServerPort, OutboundMode: settings.OutboundProxyEnable,
	}
	if settings.OutboundProxyEnable {
		command.OutboundServerAddress, command.OutboundServerPort = portPtr(settings.OutboundProxy), portPtr(settings.OutboundProxyPort)
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to set VoIP server: %w", err)
	}
	return nil
}
func (c *G5tsClient) SetVoIPSupplementaryService(ctx context.Context, settings VoIPSupplementaryService) error {
	unconditional := settings.ForwardUnconditional
	command := &VoIPSetSupplementaryServiceCommand{
		SourceModule: expandedRPCModuleName, CallWaitingEnable: settings.CallWaiting, CallHoldEnable: settings.CallHold, CallConferenceEnable: settings.ThreeWayCalling,
		CallFwdUnconditionalEnable: unconditional, CallFwdUnconditionalNumber: settings.ForwardUnconditionalNumber,
		CallFwdBusyEnable: !unconditional && settings.ForwardBusy, CallFwdBusyNumber: settings.ForwardBusyNumber,
		CallFwdNoAnswerEnable: !unconditional && settings.ForwardNoAnswer, CallFwdNoAnswerNumber: settings.ForwardNoAnswerNumber,
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to set VoIP supplementary services: %w", err)
	}
	return nil
}
func (c *G5tsClient) VoiceConfig(ctx context.Context) (VoiceConfig, error) {
	var out VoiceConfig
	if err := c.uciSection(ctx, "zwrt_voice", "config", &out); err != nil {
		return out, fmt.Errorf("failed to read voice config: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) SetVoiceWorkType(ctx context.Context, workType string) error {
	if err := callPortCommand(ctx, c, &SetVoiceWorkTypeCommand{VoiceWorkType: workType, SourceModule: expandedRPCModuleName}, nil); err != nil {
		return fmt.Errorf("failed to set voice work type: %w", err)
	}
	return nil
}
func (c *G5tsClient) SetVoiceDebug(ctx context.Context, enabled bool) error {
	if err := callPortCommand(ctx, c, &VoiceDebugVoiceSetCommand{DebugSetVoice: enabled}, nil); err != nil {
		return fmt.Errorf("failed to set voice switch: %w", err)
	}
	return nil
}
