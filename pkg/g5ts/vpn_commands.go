package g5ts

// VPN tunnel requests. Password fields must already contain ciphertext.

type TunnelConfigGetCommand struct{}

func (*TunnelConfigGetCommand) Module() string      { return "zwrt_tunnel.config" }
func (*TunnelConfigGetCommand) Method() string      { return "get" }
func (*TunnelConfigGetCommand) Authenticated() bool { return true }

type PPTPHandleCommand struct {
	Action string `json:"action"`
}

func (*PPTPHandleCommand) Module() string      { return "zwrt_tunnel.pptp" }
func (*PPTPHandleCommand) Method() string      { return "handle" }
func (*PPTPHandleCommand) Authenticated() bool { return true }

type L2TPHandleCommand struct {
	Action string `json:"action"`
}

func (*L2TPHandleCommand) Module() string      { return "zwrt_tunnel.l2tp" }
func (*L2TPHandleCommand) Method() string      { return "handle" }
func (*L2TPHandleCommand) Authenticated() bool { return true }

type GREHandleCommand struct {
	Action string `json:"action"`
}

func (*GREHandleCommand) Module() string      { return "zwrt_tunnel.gre" }
func (*GREHandleCommand) Method() string      { return "handle" }
func (*GREHandleCommand) Authenticated() bool { return true }

type IPsecHandleCommand struct {
	Action string `json:"action"`
}

func (*IPsecHandleCommand) Module() string      { return "zwrt_tunnel.ipsec" }
func (*IPsecHandleCommand) Method() string      { return "handle" }
func (*IPsecHandleCommand) Authenticated() bool { return true }

type PPTPConfigSetCommand struct {
	AutoStart     bool   `json:"auto_start" g5ts:"boolstr"`
	ServerAddress string `json:"server_address"`
	Username      string `json:"username"`
	Password      string `json:"password"`
}

func (*PPTPConfigSetCommand) Module() string                { return "zwrt_tunnel.pptp.config" }
func (*PPTPConfigSetCommand) Method() string                { return "set" }
func (*PPTPConfigSetCommand) Authenticated() bool           { return true }
func (c PPTPConfigSetCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type L2TPConfigSetCommand struct {
	AutoStart      bool   `json:"auto_start" g5ts:"boolstr"`
	ServerAddress  string `json:"server_address"`
	Username       string `json:"username"`
	Password       string `json:"password"`
	TunnelPassword string `json:"tunnel_password"`
}

func (*L2TPConfigSetCommand) Module() string                { return "zwrt_tunnel.l2tp.config" }
func (*L2TPConfigSetCommand) Method() string                { return "set" }
func (*L2TPConfigSetCommand) Authenticated() bool           { return true }
func (c L2TPConfigSetCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type GREConfigSetCommand struct {
	AutoStart     bool    `json:"auto_start" g5ts:"boolstr"`
	Level         string  `json:"level"`
	ServerAddress string  `json:"server_address"`
	Host          *string `json:"host,omitempty"`
	Remote        *string `json:"remote,omitempty"`
	RemoteIP      *string `json:"remote_ip,omitempty"`
	RemoteMask    *string `json:"remote_mask,omitempty"`
}

func (*GREConfigSetCommand) Module() string                { return "zwrt_tunnel.gre.config" }
func (*GREConfigSetCommand) Method() string                { return "set" }
func (*GREConfigSetCommand) Authenticated() bool           { return true }
func (c GREConfigSetCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type IPsecConfigSetCommand struct {
	AutoStart     bool    `json:"auto_start" g5ts:"boolstr"`
	ServerAddress string  `json:"server_address"`
	Password      string  `json:"password"`
	ShowAdv       bool    `json:"show_adv" g5ts:"boolstr"`
	RemoteAddress string  `json:"remote_address"`
	RemoteNetmask string  `json:"remote_netmask"`
	Lifetime      *string `json:"lifetime,omitempty"`
	KeyExchange   *string `json:"key_exchange,omitempty"`
	CipherP1      *string `json:"cipher_p1,omitempty"`
	HashP1        *string `json:"hash_p1,omitempty"`
	DHP1          *string `json:"dh_p1,omitempty"`
	CipherP2      *string `json:"cipher_p2,omitempty"`
	HashP2        *string `json:"hash_p2,omitempty"`
}

func (*IPsecConfigSetCommand) Module() string                { return "zwrt_tunnel.ipsec.config" }
func (*IPsecConfigSetCommand) Method() string                { return "set" }
func (*IPsecConfigSetCommand) Authenticated() bool           { return true }
func (c IPsecConfigSetCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }
