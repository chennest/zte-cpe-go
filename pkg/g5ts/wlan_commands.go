package g5ts

// Requests for zwrt_wlan and zwrt_nfc. Optional bool pointers are deliberately
// serialized as JSON strings, matching the router web UI rather than Go's bool
// representation.

type WLANUCIGetSectionCommand struct {
	Section string `json:"section"`
}

func (*WLANUCIGetSectionCommand) Module() string      { return "zwrt_wlan" }
func (*WLANUCIGetSectionCommand) Method() string      { return "wlan_uci_get_section" }
func (*WLANUCIGetSectionCommand) Authenticated() bool { return true }

type WLANIfaceReportCommand struct{}

func (*WLANIfaceReportCommand) Module() string      { return "zwrt_wlan" }
func (*WLANIfaceReportCommand) Method() string      { return "iface_report" }
func (*WLANIfaceReportCommand) Authenticated() bool { return true }

type WLANReportCommand struct{}

func (*WLANReportCommand) Module() string      { return "zwrt_wlan" }
func (*WLANReportCommand) Method() string      { return "report" }
func (*WLANReportCommand) Authenticated() bool { return true }

type WLANGetKeyCommand struct{}

func (*WLANGetKeyCommand) Module() string      { return "zwrt_wlan" }
func (*WLANGetKeyCommand) Method() string      { return "wlan_get_key" }
func (*WLANGetKeyCommand) Authenticated() bool { return true }

type WLANGetWPSStatusCommand struct{}

func (*WLANGetWPSStatusCommand) Module() string      { return "zwrt_wlan" }
func (*WLANGetWPSStatusCommand) Method() string      { return "get_wps_status" }
func (*WLANGetWPSStatusCommand) Authenticated() bool { return true }

type WLANGetScanResultsCommand struct{}

func (*WLANGetScanResultsCommand) Module() string      { return "zwrt_wlan" }
func (*WLANGetScanResultsCommand) Method() string      { return "get_scan_results" }
func (*WLANGetScanResultsCommand) Authenticated() bool { return true }

type WLANSTAStartScanCommand struct{}

func (*WLANSTAStartScanCommand) Module() string      { return "zwrt_wlan" }
func (*WLANSTAStartScanCommand) Method() string      { return "sta_start_scan" }
func (*WLANSTAStartScanCommand) Authenticated() bool { return true }

type WLANSTAConnectCommand struct {
	SSID       *string        `json:"ssid,omitempty"`
	MAC        *string        `json:"mac,omitempty"`
	Encryption *string        `json:"encryption,omitempty"`
	PSK        *string        `json:"psk,omitempty"` // Intentionally not encrypted.
	Extra      map[string]any `json:"-" g5ts:"inline"`
}

func (*WLANSTAConnectCommand) Module() string                { return "zwrt_wlan" }
func (*WLANSTAConnectCommand) Method() string                { return "sta_connect" }
func (*WLANSTAConnectCommand) Authenticated() bool           { return true }
func (c WLANSTAConnectCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type WLANSTADisconnectCommand struct{}

func (*WLANSTADisconnectCommand) Module() string      { return "zwrt_wlan" }
func (*WLANSTADisconnectCommand) Method() string      { return "sta_disconnect" }
func (*WLANSTADisconnectCommand) Authenticated() bool { return true }

type WLANGetDFSStatusCommand struct{}

func (*WLANGetDFSStatusCommand) Module() string      { return "zwrt_wlan" }
func (*WLANGetDFSStatusCommand) Method() string      { return "wlan_get_dfs_status" }
func (*WLANGetDFSStatusCommand) Authenticated() bool { return true }

type WLANGetGuestAccessLeftTimeCommand struct{}

func (*WLANGetGuestAccessLeftTimeCommand) Module() string      { return "zwrt_wlan" }
func (*WLANGetGuestAccessLeftTimeCommand) Method() string      { return "wlan_get_guest_access_left_time" }
func (*WLANGetGuestAccessLeftTimeCommand) Authenticated() bool { return true }

type WLANGetAgentListCommand struct{}

func (*WLANGetAgentListCommand) Module() string      { return "zwrt_wlan" }
func (*WLANGetAgentListCommand) Method() string      { return "get_agent_list" }
func (*WLANGetAgentListCommand) Authenticated() bool { return true }

type WLANGetAgentHistoryCommand struct{}

func (*WLANGetAgentHistoryCommand) Module() string      { return "zwrt_wlan" }
func (*WLANGetAgentHistoryCommand) Method() string      { return "get_agent_history" }
func (*WLANGetAgentHistoryCommand) Authenticated() bool { return true }

type WLANDelAgentCommand struct {
	IsTest bool   `json:"isTest"`
	MAC    string `json:"mac"`
}

func (*WLANDelAgentCommand) Module() string      { return "zwrt_wlan" }
func (*WLANDelAgentCommand) Method() string      { return "del_agent" }
func (*WLANDelAgentCommand) Authenticated() bool { return true }

type WLANGetWiFiMovingInfoCommand struct{}

func (*WLANGetWiFiMovingInfoCommand) Module() string      { return "zwrt_wlan" }
func (*WLANGetWiFiMovingInfoCommand) Method() string      { return "get_wifi_moving_info" }
func (*WLANGetWiFiMovingInfoCommand) Authenticated() bool { return true }

type WLANSetCommand struct {
	ZTEMBB       *WLANMBBSet             `json:"zte_mbb,omitempty"`
	APs          map[string]WLANAPSet    `json:"-" g5ts:"inline"`
	Radios       map[string]WLANRadioSet `json:"-" g5ts:"inline"`
	SourceModule *string                 `json:"source_module,omitempty"`
}

func (*WLANSetCommand) Module() string                { return "zwrt_wlan" }
func (*WLANSetCommand) Method() string                { return "set" }
func (*WLANSetCommand) Authenticated() bool           { return true }
func (c WLANSetCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type WLANAPSet struct {
	IsTest          *bool    `json:"isTest,omitempty"`
	Disabled        *bool    `json:"disabled,omitempty" g5ts:"boolstr"`
	SSID            *string  `json:"ssid,omitempty"`
	Isolate         *bool    `json:"isolate,omitempty" g5ts:"boolstr"`
	Hidden          *bool    `json:"hidden,omitempty" g5ts:"boolstr"`
	Encryption      *string  `json:"encryption,omitempty"`
	Key             *string  `json:"key,omitempty"`
	PMF             *bool    `json:"pmf,omitempty" g5ts:"boolstr"`
	QRImageShow     *bool    `json:"qrImageShow,omitempty" g5ts:"boolstr"`
	SyncParams      *bool    `json:"wifiSyncparasFlag,omitempty" g5ts:"boolstr"`
	MACFilter       *string  `json:"macfilter,omitempty"`
	DenyMACList     []string `json:"denymaclist,omitempty"`
	AllowMACList    []string `json:"allowmaclist,omitempty"`
	GuestActiveTime *string  `json:"guest_active_time,omitempty"`
	WPSAction       *string  `json:"wps_action,omitempty"`
	WPSSTAPIN       *string  `json:"wps_sta_pin,omitempty"`
}

func (c WLANAPSet) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type WLANRadioSet struct {
	IsTest         *bool   `json:"isTest,omitempty"`
	HWMode         *string `json:"hwmode,omitempty"`
	HTMode         *string `json:"htmode,omitempty"`
	Country        *string `json:"country,omitempty"`
	Channel        *string `json:"channel,omitempty"`
	MaxAssoc       *string `json:"maxassoc,omitempty"`
	TxPowerPercent *string `json:"txpowerpercent,omitempty"`
	ACS            *string `json:"acs,omitempty"`
}

type WLANMBBSet struct {
	IsTest      *bool          `json:"isTest,omitempty"`
	WiFiOnOff   *bool          `json:"wifi_onoff,omitempty" g5ts:"boolstr"`
	LBD         *bool          `json:"lbd,omitempty" g5ts:"boolstr"`
	EACS        *bool          `json:"eacs,omitempty" g5ts:"boolstr"`
	Beamforming *bool          `json:"beamforming,omitempty" g5ts:"boolstr"`
	WiFi6Switch *bool          `json:"wifi6_switch,omitempty" g5ts:"boolstr"`
	MeshOnOff   *bool          `json:"mesh_onoff,omitempty" g5ts:"boolstr"`
	MeshRole    *string        `json:"mesh_role,omitempty"`
	MeshStart   *bool          `json:"mesh_start,omitempty" g5ts:"boolstr"`
	WiFiMoving  *bool          `json:"wifi_moving,omitempty" g5ts:"boolstr"`
	Extra       map[string]any `json:"-" g5ts:"inline"`
}

func (c WLANMBBSet) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type NFCWiFiSetCommand struct {
	Switch int64 `json:"switch"`
	Flag   int64 `json:"flag"`
}

func (*NFCWiFiSetCommand) Module() string      { return "zwrt_nfc" }
func (*NFCWiFiSetCommand) Method() string      { return "zwrt_nfc_wifi_set" }
func (*NFCWiFiSetCommand) Authenticated() bool { return true }
