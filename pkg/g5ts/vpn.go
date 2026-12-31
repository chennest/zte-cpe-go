package g5ts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

type VPNType string

const (
	VPNTypePPTP  VPNType = "pptp"
	VPNTypeL2TP  VPNType = "l2tp"
	VPNTypeGRE   VPNType = "gre"
	VPNTypeIPsec VPNType = "ipsec"
)

func (v VPNType) String() string { return string(v) }
func ParseVPNType(value string) (VPNType, bool) {
	switch VPNType(value) {
	case VPNTypePPTP, VPNTypeL2TP, VPNTypeGRE, VPNTypeIPsec:
		return VPNType(value), true
	default:
		return "", false
	}
}

type VPNConfig struct {
	CurType *string                    `json:"cur_type"`
	PPTP    PPTPConfig                 `json:"pptp"`
	L2TP    L2TPConfig                 `json:"l2tp"`
	GRE     GREConfig                  `json:"gre"`
	IPsec   IPsecConfig                `json:"ipsec"`
	Extra   map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *VPNConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v VPNConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }
func (v *VPNConfig) CurrentType() (VPNType, bool) {
	if v.CurType == nil {
		return "", false
	}
	return ParseVPNType(*v.CurType)
}
func (v *VPNConfig) ConnectStatus() (string, bool) {
	t, ok := v.CurrentType()
	if !ok {
		return "", false
	}
	var value *string
	switch t {
	case VPNTypePPTP:
		value = v.PPTP.ConnectStatus
	case VPNTypeL2TP:
		value = v.L2TP.ConnectStatus
	case VPNTypeGRE:
		value = v.GRE.ConnectStatus
	case VPNTypeIPsec:
		value = v.IPsec.ConnectStatus
	}
	if value == nil {
		return "", false
	}
	return *value, true
}

type PPTPConfig struct {
	ServerAddress *string                    `json:"server_address"`
	Username      *string                    `json:"username"`
	Password      *string                    `json:"password"`
	AutoStart     *bool                      `json:"auto_start"`
	LocalAddress  *string                    `json:"local_address"`
	RemoteAddress *string                    `json:"remote_address"`
	ConnectStatus *string                    `json:"connect_status"`
	Extra         map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *PPTPConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v PPTPConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type L2TPConfig struct {
	ServerAddress  *string                    `json:"server_address"`
	TunnelPassword *string                    `json:"tunnel_password"`
	Username       *string                    `json:"username"`
	Password       *string                    `json:"password"`
	AutoStart      *bool                      `json:"auto_start"`
	LocalAddress   *string                    `json:"local_address"`
	RemoteAddress  *string                    `json:"remote_address"`
	ConnectStatus  *string                    `json:"connect_status"`
	Extra          map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *L2TPConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v L2TPConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type GREConfig struct {
	ServerAddress *string                    `json:"server_address"`
	AutoStart     *bool                      `json:"auto_start"`
	Level         *string                    `json:"level"`
	Host          *string                    `json:"host"`
	Remote        *string                    `json:"remote"`
	RemoteIP      *string                    `json:"remote_ip"`
	RemoteMask    *string                    `json:"remote_mask"`
	ConnectStatus *string                    `json:"connect_status"`
	Extra         map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *GREConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v GREConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type IPsecConfig struct {
	ServerAddress *string                    `json:"server_address"`
	Password      *string                    `json:"password"`
	RemoteAddress *string                    `json:"remote_address"`
	RemoteNetmask *string                    `json:"remote_netmask"`
	ShowAdv       *bool                      `json:"show_adv"`
	AutoStart     *bool                      `json:"auto_start"`
	Lifetime      *string                    `json:"lifetime"`
	KeyExchange   *string                    `json:"key_exchange"`
	CipherP1      *string                    `json:"cipher_p1"`
	HashP1        *string                    `json:"hash_p1"`
	DHP1          *string                    `json:"dh_p1"`
	CipherP2      *string                    `json:"cipher_p2"`
	HashP2        *string                    `json:"hash_p2"`
	ConnectStatus *string                    `json:"connect_status"`
	Extra         map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *IPsecConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v IPsecConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type PPTPSettings struct {
	AutoStart     bool   `json:"auto_start"`
	ServerAddress string `json:"server_address"`
	Username      string `json:"username"`
	Password      string `json:"password"`
}
type L2TPSettings struct {
	AutoStart      bool   `json:"auto_start"`
	ServerAddress  string `json:"server_address"`
	Username       string `json:"username"`
	Password       string `json:"password"`
	TunnelPassword string `json:"tunnel_password"`
}
type GRESettings struct {
	AutoStart     bool   `json:"auto_start"`
	Level         string `json:"level"`
	ServerAddress string `json:"server_address"`
	Host          string `json:"host"`
	Remote        string `json:"remote"`
	RemoteIP      string `json:"remote_ip"`
	RemoteMask    string `json:"remote_mask"`
}
type IPsecSettings struct {
	AutoStart     bool           `json:"auto_start"`
	ServerAddress string         `json:"server_address"`
	Password      string         `json:"password"`
	RemoteAddress string         `json:"remote_address"`
	RemoteNetmask string         `json:"remote_netmask"`
	Advanced      *IPsecAdvanced `json:"advanced,omitempty"`
}
type IPsecAdvanced struct {
	Lifetime    string `json:"lifetime"`
	KeyExchange string `json:"key_exchange"`
	CipherP1    string `json:"cipher_p1"`
	HashP1      string `json:"hash_p1"`
	DHP1        string `json:"dh_p1"`
	CipherP2    string `json:"cipher_p2"`
	HashP2      string `json:"hash_p2"`
}

// VPNClientSettings is the Go representation of Rust's tagged enum. Exactly
// one member must be non-nil before SetVPNClient.
type VPNClientSettings struct {
	PPTP  *PPTPSettings  `json:"pptp,omitempty"`
	L2TP  *L2TPSettings  `json:"l2tp,omitempty"`
	GRE   *GRESettings   `json:"gre,omitempty"`
	IPsec *IPsecSettings `json:"ipsec,omitempty"`
}

func (v VPNClientSettings) MarshalJSON() ([]byte, error) {
	typ, err := v.Type()
	if err != nil {
		return nil, err
	}
	var value any
	switch typ {
	case VPNTypePPTP:
		value = v.PPTP
	case VPNTypeL2TP:
		value = v.L2TP
	case VPNTypeGRE:
		value = v.GRE
	case VPNTypeIPsec:
		value = v.IPsec
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, err
	}
	object["type"] = typ
	return json.Marshal(object)
}

func (v VPNClientSettings) Type() (VPNType, error) {
	var typ VPNType
	count := 0
	if v.PPTP != nil {
		typ, count = VPNTypePPTP, count+1
	}
	if v.L2TP != nil {
		typ, count = VPNTypeL2TP, count+1
	}
	if v.GRE != nil {
		typ, count = VPNTypeGRE, count+1
	}
	if v.IPsec != nil {
		typ, count = VPNTypeIPsec, count+1
	}
	if count != 1 {
		return "", fmt.Errorf("VPN settings must select exactly one tunnel, got %d", count)
	}
	return typ, nil
}
func portStringOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
func portBoolOr(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}
func NewVPNClientSettingsFromConfig(config *VPNConfig, typ VPNType) (VPNClientSettings, error) {
	if config == nil {
		return VPNClientSettings{}, errors.New("VPN config must not be nil")
	}
	switch typ {
	case VPNTypePPTP:
		c := &config.PPTP
		return VPNClientSettings{PPTP: &PPTPSettings{AutoStart: portBoolOr(c.AutoStart, true), ServerAddress: portStringOrEmpty(c.ServerAddress), Username: portStringOrEmpty(c.Username), Password: portStringOrEmpty(c.Password)}}, nil
	case VPNTypeL2TP:
		c := &config.L2TP
		return VPNClientSettings{L2TP: &L2TPSettings{AutoStart: portBoolOr(c.AutoStart, true), ServerAddress: portStringOrEmpty(c.ServerAddress), Username: portStringOrEmpty(c.Username), Password: portStringOrEmpty(c.Password), TunnelPassword: portStringOrEmpty(c.TunnelPassword)}}, nil
	case VPNTypeGRE:
		c := &config.GRE
		return VPNClientSettings{GRE: &GRESettings{AutoStart: portBoolOr(c.AutoStart, true), Level: portStringOrEmpty(c.Level), ServerAddress: portStringOrEmpty(c.ServerAddress), Host: portStringOrEmpty(c.Host), Remote: portStringOrEmpty(c.Remote), RemoteIP: portStringOrEmpty(c.RemoteIP), RemoteMask: portStringOrEmpty(c.RemoteMask)}}, nil
	case VPNTypeIPsec:
		c := &config.IPsec
		s := &IPsecSettings{AutoStart: portBoolOr(c.AutoStart, true), ServerAddress: portStringOrEmpty(c.ServerAddress), Password: portStringOrEmpty(c.Password), RemoteAddress: portStringOrEmpty(c.RemoteAddress), RemoteNetmask: portStringOrEmpty(c.RemoteNetmask)}
		if portBoolOr(c.ShowAdv, false) {
			s.Advanced = &IPsecAdvanced{Lifetime: portStringOrEmpty(c.Lifetime), KeyExchange: portStringOrEmpty(c.KeyExchange), CipherP1: portStringOrEmpty(c.CipherP1), HashP1: portStringOrEmpty(c.HashP1), DHP1: portStringOrEmpty(c.DHP1), CipherP2: portStringOrEmpty(c.CipherP2), HashP2: portStringOrEmpty(c.HashP2)}
		}
		return VPNClientSettings{IPsec: s}, nil
	default:
		return VPNClientSettings{}, fmt.Errorf("unsupported VPN type %q", typ)
	}
}

func (c *G5tsClient) VPNConfig(ctx context.Context) (VPNConfig, error) {
	var config VPNConfig
	if err := callPortCommand(ctx, c, &TunnelConfigGetCommand{}, &config); err != nil {
		return config, fmt.Errorf("failed to get VPN configuration: %w", err)
	}
	fields := []**string{&config.PPTP.Password, &config.L2TP.Password, &config.L2TP.TunnelPassword, &config.IPsec.Password}
	for _, field := range fields {
		if *field == nil {
			continue
		}
		plain, err := c.decrypt(**field)
		if err != nil {
			return config, fmt.Errorf("failed to decrypt VPN password: %w", err)
		}
		*field = portPtr(plain)
	}
	return config, nil
}
func (c *G5tsClient) VPNConnect(ctx context.Context, typ VPNType) error {
	return c.vpnHandle(ctx, typ, "connect")
}
func (c *G5tsClient) VPNDisconnect(ctx context.Context, typ VPNType) error {
	return c.vpnHandle(ctx, typ, "disconnect")
}
func (c *G5tsClient) vpnHandle(ctx context.Context, typ VPNType, action string) error {
	var command UbusCommand
	switch typ {
	case VPNTypePPTP:
		command = &PPTPHandleCommand{Action: action}
	case VPNTypeL2TP:
		command = &L2TPHandleCommand{Action: action}
	case VPNTypeGRE:
		command = &GREHandleCommand{Action: action}
	case VPNTypeIPsec:
		command = &IPsecHandleCommand{Action: action}
	default:
		return fmt.Errorf("unsupported VPN type %q", typ)
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to %s %s tunnel: %w", action, typ, err)
	}
	return nil
}
func (c *G5tsClient) SetVPNClient(ctx context.Context, settings VPNClientSettings) error {
	typ, err := settings.Type()
	if err != nil {
		return err
	}
	var current VPNConfig
	if err := callPortCommand(ctx, c, &TunnelConfigGetCommand{}, &current); err != nil {
		return fmt.Errorf("failed to get VPN configuration: %w", err)
	}
	if currentType, ok := current.CurrentType(); ok {
		if status, exists := current.ConnectStatus(); exists && status == "connected" {
			if err := c.VPNDisconnect(ctx, currentType); err != nil {
				return err
			}
		}
	}
	var command UbusCommand
	switch typ {
	case VPNTypePPTP:
		s := settings.PPTP
		password, err := c.encrypt(s.Password)
		if err != nil {
			return err
		}
		command = &PPTPConfigSetCommand{AutoStart: s.AutoStart, ServerAddress: s.ServerAddress, Username: s.Username, Password: password}
	case VPNTypeL2TP:
		s := settings.L2TP
		password, err := c.encrypt(s.Password)
		if err != nil {
			return err
		}
		tunnelPassword, err := c.encrypt(s.TunnelPassword)
		if err != nil {
			return err
		}
		command = &L2TPConfigSetCommand{AutoStart: s.AutoStart, ServerAddress: s.ServerAddress, Username: s.Username, Password: password, TunnelPassword: tunnelPassword}
	case VPNTypeGRE:
		s := settings.GRE
		set := &GREConfigSetCommand{AutoStart: s.AutoStart, Level: s.Level, ServerAddress: s.ServerAddress}
		if s.Level == "3" {
			set.Host, set.Remote, set.RemoteIP, set.RemoteMask = portPtr(s.Host), portPtr(s.Remote), portPtr(s.RemoteIP), portPtr(s.RemoteMask)
		}
		command = set
	case VPNTypeIPsec:
		s := settings.IPsec
		password, err := c.encrypt(s.Password)
		if err != nil {
			return err
		}
		set := &IPsecConfigSetCommand{AutoStart: s.AutoStart, ServerAddress: s.ServerAddress, Password: password, ShowAdv: s.Advanced != nil, RemoteAddress: s.RemoteAddress, RemoteNetmask: s.RemoteNetmask}
		if a := s.Advanced; a != nil {
			set.Lifetime, set.KeyExchange, set.CipherP1, set.HashP1 = portPtr(a.Lifetime), portPtr(a.KeyExchange), portPtr(a.CipherP1), portPtr(a.HashP1)
			set.DHP1, set.CipherP2, set.HashP2 = portPtr(a.DHP1), portPtr(a.CipherP2), portPtr(a.HashP2)
		}
		command = set
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to set %s settings: %w", typ, err)
	}
	return nil
}
