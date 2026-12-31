package g5ts

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	wlanReloadDefaultTimeout = 120 * time.Second
	meshDeployDefaultTimeout = 300 * time.Second
	wifiMovingDefaultTimeout = 150 * time.Second
)

// Variables keep the firmware's defaults while allowing local tests to avoid
// real-time waiting. They are not safe to change concurrently with requests.
var (
	wlanReloadTimeout    = wlanReloadDefaultTimeout
	meshDeployTimeout    = meshDeployDefaultTimeout
	wifiMovingTimeout    = wifiMovingDefaultTimeout
	wlanInitialDelay     = 2 * time.Second
	wlanPollInterval     = time.Second
	meshPollInterval     = 2 * time.Second
	wifiMovingPollPeriod = 3 * time.Second
)

type WLANReport struct {
	LoadStatus          *string                    `json:"load_status"`
	DFSStatus           *string                    `json:"dfs_status"`
	MeshDeployed        *string                    `json:"mesh_deployed"`
	MeshDeployingStatus *string                    `json:"mesh_deploying_status"`
	MeshSetStatus       *string                    `json:"mesh_set_status"`
	WiFiOnOff           *bool                      `json:"wifi_onoff"`
	LBDEnable           *bool                      `json:"lbd_enable"`
	MLOEnable           *string                    `json:"mlo_enable"`
	Main2GSSID          *string                    `json:"main2g_ssid"`
	Main2GAuthMode      *string                    `json:"main2g_authmode"`
	Main5GSSID          *string                    `json:"main5g_ssid"`
	Main5GAuthMode      *string                    `json:"main5g_authmode"`
	WiFiStartMode       *string                    `json:"wifi_start_mode"`
	Radio2              *string                    `json:"radio2"`
	Radio5              *string                    `json:"radio5"`
	Radio6              *string                    `json:"radio6"`
	Radio2Disabled      *bool                      `json:"radio2_disabled"`
	Radio5Disabled      *bool                      `json:"radio5_disabled"`
	Extra               map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANReport) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANReport) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }
func (v *WLANReport) Radio2G() string {
	if v.Radio2 != nil && *v.Radio2 != "" {
		return *v.Radio2
	}
	return "radio2"
}
func (v *WLANReport) Radio5G() string {
	if v.Radio5 != nil && *v.Radio5 != "" {
		return *v.Radio5
	}
	return "radio5"
}

type WLANIface struct {
	SectionName *string                    `json:"section_name"`
	SSID        *string                    `json:"ssid"`
	Encryption  *string                    `json:"encryption"`
	Hidden      *bool                      `json:"hidden"`
	Disabled    *bool                      `json:"disabled"`
	KeyEncode   *string                    `json:"key_encode,omitempty"`
	Key         *string                    `json:"key,omitempty" g5ts:"skipdecode"`
	MaxAssoc    *int64                     `json:"maxassoc"`
	Extra       map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANIface) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANIface) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type wlanRawKey struct {
	SectionName *string `json:"section_name"`
	KeyEncode   *string `json:"key_encode"`
}

func (v *wlanRawKey) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }

type wlanIfaceReportRaw struct {
	Ifaces []WLANIface `json:"ifaces"`
}

func (v *wlanIfaceReportRaw) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }

type wlanKeysRaw struct {
	WLANKeys []wlanRawKey `json:"wlan_keys"`
}

func (v *wlanKeysRaw) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }

type wlanWPSRaw struct {
	Status []WLANWPSStatus `json:"wifi_wps_status_info"`
}

func (v *wlanWPSRaw) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }

type wlanScanRaw struct {
	Results []WLANScanResult `json:"scan_results"`
}

func (v *wlanScanRaw) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }

type wlanGuestTimesRaw struct {
	Times []WLANGuestLeftTime `json:"wlan_guest_left_time_info"`
}

func (v *wlanGuestTimesRaw) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }

type wlanAgentHistoryRaw struct {
	List *string `json:"agent_history_list"`
}

func (v *wlanAgentHistoryRaw) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }

type WLANAPConfig struct {
	SSID            *string                    `json:"ssid"`
	Encryption      *string                    `json:"encryption"`
	Disabled        *bool                      `json:"disabled"`
	Hidden          *bool                      `json:"hidden"`
	Isolate         *bool                      `json:"isolate"`
	PMF             *bool                      `json:"pmf"`
	MACFilter       *string                    `json:"macfilter"`
	ACLList         []string                   `json:"acl_list"`
	SyncParams      *bool                      `json:"wifiSyncparasFlag"`
	DefaultKey      *bool                      `json:"wifiDefaultKeyFlag"`
	QRImageShow     *bool                      `json:"qrImageShow"`
	GuestActiveTime *int64                     `json:"guest_active_time"`
	MACAddr         *string                    `json:"macaddr"`
	Extra           map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANAPConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANAPConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WLANRadioConfig struct {
	Band           *string                    `json:"band"`
	Channel        *string                    `json:"channel"`
	HTMode         *string                    `json:"htmode"`
	HWMode         *string                    `json:"hwmode"`
	Country        *string                    `json:"country"`
	MaxAssoc       *string                    `json:"maxassoc"`
	TxPowerPercent *string                    `json:"txpowerpercent"`
	LastACSTime    *string                    `json:"last_acs_time"`
	Disabled       *bool                      `json:"disabled"`
	Extra          map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANRadioConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANRadioConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WLANMBBConfig struct {
	WiFiOnOff       *bool                      `json:"wifi_onoff"`
	WiFiOnOffByUser *bool                      `json:"wifi_onoff_by_user"`
	MeshOnOff       *bool                      `json:"mesh_onoff"`
	LBD             *bool                      `json:"lbd"`
	EACS            *bool                      `json:"eacs"`
	Beamforming     *bool                      `json:"beamforming"`
	WiFi6Switch     *bool                      `json:"wifi6_switch"`
	WPSOnOff        *string                    `json:"wps_onoff"`
	Extra           map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANMBBConfig) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANMBBConfig) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WLANWPSStatus struct {
	SectionName *string                    `json:"section_name"`
	WPSStatus   *string                    `json:"wps_status"`
	WPSAction   *string                    `json:"wps_action"`
	Remaining   *int64                     `json:"remaining"`
	Extra       map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANWPSStatus) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANWPSStatus) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WLANScanResult struct {
	SSID       *string                    `json:"ssid"`
	MAC        *string                    `json:"mac"`
	Encryption *string                    `json:"encryption"`
	RSSI       *int64                     `json:"rssi"`
	CtrlCh     *int64                     `json:"ctrl_ch"`
	Flag       *bool                      `json:"flag"`
	Extra      map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANScanResult) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANScanResult) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WLANDFSStatus struct {
	DFSStatus *string                    `json:"dfs_status"`
	Extra     map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANDFSStatus) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANDFSStatus) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WLANGuestLeftTime struct {
	SectionName   *string                    `json:"section_name"`
	GuestLeftTime *int64                     `json:"guest_left_time"`
	Extra         map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WLANGuestLeftTime) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WLANGuestLeftTime) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type MeshAgentList struct {
	AgentCount    *int64                     `json:"agent_count"`
	AgentInfoList []MeshAgent                `json:"agent_info_list"`
	Extra         map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *MeshAgentList) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v MeshAgentList) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type MeshAgent struct {
	AgentMAC  *string                    `json:"agent_mac"`
	UpMAC     *string                    `json:"up_mac"`
	AssocTime *int64                     `json:"assoc_time"`
	RSSI      *int64                     `json:"rssi"`
	AgentType *string                    `json:"agent_type"`
	IPAddress *string                    `json:"ip_address"`
	ModelName *string                    `json:"model_name"`
	STA2G     *string                    `json:"sta_2g"`
	STA5G     *string                    `json:"sta_5g"`
	Extra     map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *MeshAgent) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v MeshAgent) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WiFiMovingInfo struct {
	WiFiMovingStatus *string                    `json:"wifi_moving_status"`
	SSID             *string                    `json:"ssid"`
	Key              *string                    `json:"key"`
	Extra            map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WiFiMovingInfo) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WiFiMovingInfo) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WLANAPSettings struct {
	Enabled     bool
	SSID        string
	Hidden      bool
	Isolate     bool
	Encryption  string
	Password    *string
	PMF         bool
	QRImageShow *bool
	SyncParams  *bool
}

type WLANInitialSettings struct {
	BandSteering bool
	SSID2G       string
	Encryption2G string
	Password2G   string
	SyncParams   bool
	SSID5G       string
	Encryption5G string
	Password5G   string
}

type WLANRadioSettings struct {
	HWMode     string
	Country    string
	Channel    string
	MaxClients string
	HTMode     *string
}

type WLANCoverage string

const (
	WLANCoverageLong   WLANCoverage = "long"
	WLANCoverageMedium WLANCoverage = "medium"
	WLANCoverageShort  WLANCoverage = "short"
)

func (c WLANCoverage) TxPowerPercent() string {
	switch c {
	case WLANCoverageLong:
		return "100"
	case WLANCoverageMedium:
		return "80"
	default:
		return "40"
	}
}
func WLANCoverageFromTxPowerPercent(value string) WLANCoverage {
	switch value {
	case "100":
		return WLANCoverageLong
	case "80":
		return WLANCoverageMedium
	default:
		return WLANCoverageShort
	}
}

type WLANMACFilterMode string

const (
	WLANMACFilterAllow   WLANMACFilterMode = "allow"
	WLANMACFilterDeny    WLANMACFilterMode = "deny"
	WLANMACFilterDisable WLANMACFilterMode = "disable"
)

func (m WLANMACFilterMode) String() string { return string(m) }
func ParseWLANMACFilterMode(value string) (WLANMACFilterMode, bool) {
	switch value {
	case "allow", "1":
		return WLANMACFilterAllow, true
	case "deny", "2":
		return WLANMACFilterDeny, true
	case "disable", "0":
		return WLANMACFilterDisable, true
	default:
		return "", false
	}
}

type WPSAction struct{ StationPIN *string }

func WPSPushButton() WPSAction           { return WPSAction{} }
func WPSStationPIN(pin string) WPSAction { return WPSAction{StationPIN: portPtr(pin)} }

func (c *G5tsClient) encodeWLANKey(key string) (string, error) {
	encoded, err := c.encrypt(base64.StdEncoding.EncodeToString([]byte(key)))
	if err != nil {
		return "", fmt.Errorf("encrypt Wi-Fi key: %w", err)
	}
	return encoded, nil
}
func (c *G5tsClient) decodeWLANKey(keyEncode string) (string, error) {
	if keyEncode == "" {
		return "", nil
	}
	decoded, err := c.decrypt(keyEncode)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt Wi-Fi key: %w", err)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(decoded))
	if err != nil {
		return "", fmt.Errorf("Wi-Fi key is not base64: %w", err)
	}
	return strings.ToValidUTF8(string(raw), "\uFFFD"), nil
}

func (c *G5tsClient) WLANReport(ctx context.Context) (WLANReport, error) {
	var out WLANReport
	if err := callPortCommand(ctx, c, &WLANReportCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get Wi-Fi status: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) WLANIfaces(ctx context.Context) ([]WLANIface, error) {
	var raw wlanIfaceReportRaw
	if err := callPortCommand(ctx, c, &WLANIfaceReportCommand{}, &raw); err != nil {
		return nil, fmt.Errorf("failed to get Wi-Fi interfaces: %w", err)
	}
	if raw.Ifaces == nil {
		raw.Ifaces = []WLANIface{}
	}
	for i := range raw.Ifaces {
		iface := &raw.Ifaces[i]
		if iface.KeyEncode == nil {
			continue
		}
		encoded := *iface.KeyEncode
		iface.KeyEncode = nil
		decoded, err := c.decodeWLANKey(encoded)
		if err != nil {
			decoded = encoded
		}
		iface.Key = portPtr(decoded)
	}
	return raw.Ifaces, nil
}
func (c *G5tsClient) WLANKeys(ctx context.Context) (map[string]string, error) {
	var raw wlanKeysRaw
	if err := callPortCommand(ctx, c, &WLANGetKeyCommand{}, &raw); err != nil {
		return nil, fmt.Errorf("failed to get Wi-Fi keys: %w", err)
	}
	keys := make(map[string]string)
	for _, item := range raw.WLANKeys {
		if item.SectionName == nil {
			continue
		}
		encoded := ""
		if item.KeyEncode != nil {
			encoded = *item.KeyEncode
		}
		decoded, err := c.decodeWLANKey(encoded)
		if err != nil {
			return nil, err
		}
		keys[*item.SectionName] = decoded
	}
	return keys, nil
}
func (c *G5tsClient) WLANSection(ctx context.Context, section string, out any) error {
	if out == nil {
		return errors.New("Wi-Fi section output must not be nil")
	}
	if err := callPortCommand(ctx, c, &WLANUCIGetSectionCommand{Section: section}, out); err != nil {
		return fmt.Errorf("failed to get Wi-Fi section %s: %w", section, err)
	}
	return nil
}
func (c *G5tsClient) WLANAP(ctx context.Context, section string) (WLANAPConfig, error) {
	var out WLANAPConfig
	err := c.WLANSection(ctx, section, &out)
	return out, err
}
func (c *G5tsClient) WLANRadio(ctx context.Context, section string) (WLANRadioConfig, error) {
	var out WLANRadioConfig
	err := c.WLANSection(ctx, section, &out)
	return out, err
}
func (c *G5tsClient) WLANMBB(ctx context.Context) (WLANMBBConfig, error) {
	var out WLANMBBConfig
	err := c.WLANSection(ctx, "zte_mbb", &out)
	return out, err
}
func (c *G5tsClient) WLANWPSStatus(ctx context.Context) ([]WLANWPSStatus, error) {
	var raw wlanWPSRaw
	if err := callPortCommand(ctx, c, &WLANGetWPSStatusCommand{}, &raw); err != nil {
		return nil, fmt.Errorf("failed to get WPS status: %w", err)
	}
	if raw.Status == nil {
		raw.Status = []WLANWPSStatus{}
	}
	return raw.Status, nil
}
func (c *G5tsClient) WLANScanResults(ctx context.Context) ([]WLANScanResult, error) {
	var raw wlanScanRaw
	if err := callPortCommand(ctx, c, &WLANGetScanResultsCommand{}, &raw); err != nil {
		return nil, fmt.Errorf("failed to get scan results: %w", err)
	}
	if raw.Results == nil {
		raw.Results = []WLANScanResult{}
	}
	return raw.Results, nil
}
func (c *G5tsClient) WLANSTAStartScan(ctx context.Context) error {
	if err := callPortCommand(ctx, c, &WLANSTAStartScanCommand{}, nil); err != nil {
		return fmt.Errorf("failed to start scan: %w", err)
	}
	return nil
}
func (c *G5tsClient) WLANSTAConnect(ctx context.Context, command *WLANSTAConnectCommand) error {
	if command == nil {
		return errors.New("station connect command must not be nil")
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to connect AP bridge: %w", err)
	}
	return nil
}
func (c *G5tsClient) WLANSTADisconnect(ctx context.Context) error {
	if err := callPortCommand(ctx, c, &WLANSTADisconnectCommand{}, nil); err != nil {
		return fmt.Errorf("failed to disconnect AP bridge: %w", err)
	}
	return nil
}
func (c *G5tsClient) WLANDFSStatus(ctx context.Context) (WLANDFSStatus, error) {
	var out WLANDFSStatus
	if err := callPortCommand(ctx, c, &WLANGetDFSStatusCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get DFS status: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) WLANGuestLeftTime(ctx context.Context) ([]WLANGuestLeftTime, error) {
	var raw wlanGuestTimesRaw
	if err := callPortCommand(ctx, c, &WLANGetGuestAccessLeftTimeCommand{}, &raw); err != nil {
		return nil, fmt.Errorf("failed to get guest access time: %w", err)
	}
	if raw.Times == nil {
		raw.Times = []WLANGuestLeftTime{}
	}
	return raw.Times, nil
}
func (c *G5tsClient) MeshAgents(ctx context.Context) (MeshAgentList, error) {
	var out MeshAgentList
	if err := callPortCommand(ctx, c, &WLANGetAgentListCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get mesh agents: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) MeshAgentHistory(ctx context.Context) ([]string, error) {
	var raw wlanAgentHistoryRaw
	if err := callPortCommand(ctx, c, &WLANGetAgentHistoryCommand{}, &raw); err != nil {
		return nil, fmt.Errorf("failed to get mesh agent history: %w", err)
	}
	if raw.List == nil {
		return []string{}, nil
	}
	parts := strings.Split(*raw.List, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if mac := strings.TrimSpace(part); mac != "" {
			out = append(out, strings.ToUpper(mac))
		}
	}
	return out, nil
}
func (c *G5tsClient) DeleteMeshAgent(ctx context.Context, mac string) error {
	if err := callPortCommand(ctx, c, &WLANDelAgentCommand{MAC: mac}, nil); err != nil {
		return fmt.Errorf("failed to remove mesh agent: %w", err)
	}
	return nil
}
func (c *G5tsClient) WiFiMovingInfo(ctx context.Context) (WiFiMovingInfo, error) {
	var out WiFiMovingInfo
	if err := callPortCommand(ctx, c, &WLANGetWiFiMovingInfoCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get Wi-Fi moving state: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) SetWLAN(ctx context.Context, command *WLANSetCommand) error {
	if command == nil {
		return errors.New("Wi-Fi command must not be nil")
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to apply Wi-Fi settings: %w", err)
	}
	return nil
}
func (c *G5tsClient) setWLANAndWait(ctx context.Context, command *WLANSetCommand) error {
	if err := c.SetWLAN(ctx, command); err != nil {
		return err
	}
	return c.WaitWLANIdle(ctx)
}
func (c *G5tsClient) WaitWLANIdle(ctx context.Context) error {
	deadline := time.Now().Add(wlanReloadTimeout)
	if err := portSleep(ctx, wlanInitialDelay); err != nil {
		return err
	}
	for {
		status, err := c.WLANReport(ctx)
		if err == nil && status.LoadStatus != nil && *status.LoadStatus == "idle" {
			return nil
		}
		if !time.Now().Before(deadline) {
			return errors.New("timed out waiting for the Wi-Fi module to apply the settings")
		}
		if err := portSleep(ctx, wlanPollInterval); err != nil {
			return err
		}
	}
}
func (c *G5tsClient) wlanAPSet(settings WLANAPSettings) (WLANAPSet, error) {
	ap := WLANAPSet{
		IsTest: portPtr(false), QRImageShow: settings.QRImageShow, SyncParams: settings.SyncParams,
		Disabled: portPtr(!settings.Enabled), SSID: portPtr(settings.SSID), Isolate: portPtr(settings.Isolate),
		Hidden: portPtr(settings.Hidden), Encryption: portPtr(settings.Encryption),
	}
	if settings.Encryption != "none" {
		if settings.Password == nil {
			return ap, fmt.Errorf("a password is required for encryption %s", settings.Encryption)
		}
		key, err := c.encodeWLANKey(*settings.Password)
		if err != nil {
			return ap, err
		}
		ap.Key = portPtr(key)
	}
	if settings.Encryption == "psk2+ccmp" || settings.Encryption == "psk-mixed+tkip+ccmp" {
		ap.PMF = portPtr(settings.PMF)
	}
	return ap, nil
}
func (c *G5tsClient) SetWLANAPs(ctx context.Context, settings map[string]WLANAPSettings) error {
	command := &WLANSetCommand{APs: make(map[string]WLANAPSet), SourceModule: portPtr(expandedRPCModuleName)}
	for section, item := range settings {
		ap, err := c.wlanAPSet(item)
		if err != nil {
			return err
		}
		command.APs[section] = ap
	}
	return c.setWLANAndWait(ctx, command)
}
func (c *G5tsClient) SetWLANAPEnabled(ctx context.Context, sections []string, enabled bool) error {
	command := &WLANSetCommand{APs: make(map[string]WLANAPSet), SourceModule: portPtr(expandedRPCModuleName)}
	for _, section := range sections {
		command.APs[section] = WLANAPSet{IsTest: portPtr(false), Disabled: portPtr(!enabled)}
	}
	return c.setWLANAndWait(ctx, command)
}
func (c *G5tsClient) SetWLANInitial(ctx context.Context, settings WLANInitialSettings) error {
	key2G, err := c.encodeWLANKey(settings.Password2G)
	if err != nil {
		return err
	}
	main2G := WLANAPSet{SSID: portPtr(settings.SSID2G), Encryption: portPtr(settings.Encryption2G), Key: portPtr(key2G), SyncParams: portPtr(settings.SyncParams)}
	main5G := main2G
	if !settings.BandSteering {
		key5G, err := c.encodeWLANKey(settings.Password5G)
		if err != nil {
			return err
		}
		main5G = WLANAPSet{SSID: portPtr(settings.SSID5G), Encryption: portPtr(settings.Encryption5G), Key: portPtr(key5G)}
	}
	return c.SetWLAN(ctx, &WLANSetCommand{
		ZTEMBB: &WLANMBBSet{LBD: portPtr(settings.BandSteering)}, SourceModule: portPtr(expandedRPCModuleName),
		APs: map[string]WLANAPSet{"main_2g": main2G, "main_5g": main5G},
	})
}
func isWLANAPSection(name string) bool {
	return !strings.Contains(name, "sta") && !strings.Contains(name, "backhaul")
}
func (c *G5tsClient) wlanAPSections(ctx context.Context) ([]string, error) {
	var raw wlanIfaceReportRaw
	if err := callPortCommand(ctx, c, &WLANIfaceReportCommand{}, &raw); err != nil {
		return nil, fmt.Errorf("failed to get Wi-Fi interfaces: %w", err)
	}
	sections := make([]string, 0, len(raw.Ifaces))
	for _, iface := range raw.Ifaces {
		if iface.SectionName != nil && isWLANAPSection(*iface.SectionName) {
			sections = append(sections, *iface.SectionName)
		}
	}
	return sections, nil
}
func (c *G5tsClient) SetWLANMACFilter(ctx context.Context, mode WLANMACFilterMode, macs []string) error {
	ap := WLANAPSet{IsTest: portPtr(false), MACFilter: portPtr(mode.String())}
	if mode == WLANMACFilterDeny {
		ap.DenyMACList = macs
	}
	if mode == WLANMACFilterAllow {
		ap.AllowMACList = macs
	}
	sections, err := c.wlanAPSections(ctx)
	if err != nil {
		return err
	}
	command := &WLANSetCommand{APs: make(map[string]WLANAPSet)}
	for _, section := range sections {
		command.APs[section] = ap
	}
	return c.SetWLAN(ctx, command)
}
func (c *G5tsClient) SetWLANMACFilterMode(ctx context.Context, mode WLANMACFilterMode) error {
	sections, err := c.wlanAPSections(ctx)
	if err != nil {
		return err
	}
	command := &WLANSetCommand{APs: make(map[string]WLANAPSet)}
	for _, section := range sections {
		command.APs[section] = WLANAPSet{IsTest: portPtr(false), MACFilter: portPtr(mode.String())}
	}
	return c.setWLANAndWait(ctx, command)
}
func (c *G5tsClient) OptimizeWLANChannel(ctx context.Context) error {
	return c.setWLANAndWait(ctx, &WLANSetCommand{Radios: map[string]WLANRadioSet{"radio2": {ACS: portPtr("1")}}})
}
func (c *G5tsClient) SetWLANAutoChannel(ctx context.Context, enabled bool) error {
	return c.setWLANAndWait(ctx, &WLANSetCommand{ZTEMBB: &WLANMBBSet{IsTest: portPtr(false), EACS: portPtr(enabled)}})
}
func (c *G5tsClient) SetWLANMBBFields(ctx context.Context, fields map[string]any) error {
	return c.SetWLAN(ctx, &WLANSetCommand{ZTEMBB: &WLANMBBSet{Extra: fields}})
}
func (c *G5tsClient) SetWLANBeamforming(ctx context.Context, enabled bool) error {
	return c.setWLANAndWait(ctx, &WLANSetCommand{ZTEMBB: &WLANMBBSet{IsTest: portPtr(false), Beamforming: portPtr(enabled)}})
}
func (c *G5tsClient) SetWLANCountry(ctx context.Context, country string) error {
	report, err := c.WLANReport(ctx)
	if err != nil {
		return err
	}
	radio := WLANRadioSet{IsTest: portPtr(false), Country: portPtr(country)}
	return c.setWLANAndWait(ctx, &WLANSetCommand{Radios: map[string]WLANRadioSet{report.Radio2G(): radio, report.Radio5G(): radio}})
}
func (c *G5tsClient) SetWLANCoverage(ctx context.Context, coverage WLANCoverage) error {
	report, err := c.WLANReport(ctx)
	if err != nil {
		return err
	}
	radio := WLANRadioSet{TxPowerPercent: portPtr(coverage.TxPowerPercent())}
	return c.setWLANAndWait(ctx, &WLANSetCommand{Radios: map[string]WLANRadioSet{report.Radio2G(): radio, report.Radio5G(): radio}})
}
func (c *G5tsClient) SetWLANGuest(ctx context.Context, enabled bool, minutes uint32) error {
	ap := WLANAPSet{Disabled: portPtr(!enabled), GuestActiveTime: portPtr(strconv.FormatUint(uint64(minutes), 10))}
	return c.setWLANAndWait(ctx, &WLANSetCommand{APs: map[string]WLANAPSet{"guest_2g": ap, "guest_5g": ap}})
}
func (c *G5tsClient) SetWLANEnabled(ctx context.Context, enabled bool, bandSteering *bool) error {
	mbb := &WLANMBBSet{WiFiOnOff: portPtr(enabled)}
	if enabled {
		mbb.LBD = bandSteering
	}
	return c.setWLANAndWait(ctx, &WLANSetCommand{ZTEMBB: mbb})
}
func (c *G5tsClient) SetWLANRadios(ctx context.Context, radio2G, radio5G WLANRadioSettings, wifi6 bool) error {
	report, err := c.WLANReport(ctx)
	if err != nil {
		return err
	}
	toSet := func(r WLANRadioSettings) WLANRadioSet {
		return WLANRadioSet{IsTest: portPtr(false), HWMode: portPtr(r.HWMode), Country: portPtr(r.Country), Channel: portPtr(r.Channel), MaxAssoc: portPtr(r.MaxClients), HTMode: r.HTMode}
	}
	return c.setWLANAndWait(ctx, &WLANSetCommand{
		ZTEMBB: &WLANMBBSet{WiFi6Switch: portPtr(wifi6)},
		Radios: map[string]WLANRadioSet{report.Radio2G(): toSet(radio2G), report.Radio5G(): toSet(radio5G)},
	})
}
func (c *G5tsClient) StartWPS(ctx context.Context, section string, action WPSAction, bothBands bool) error {
	ap := WLANAPSet{IsTest: portPtr(false), WPSAction: portPtr("pbc")}
	if action.StationPIN != nil {
		ap.WPSAction = portPtr("sta_pin")
		ap.WPSSTAPIN = action.StationPIN
	}
	sections := map[string]WLANAPSet{section: ap}
	if bothBands {
		other := "guest_5g"
		if section == "main_2g" {
			other = "main_5g"
		}
		sections[other] = ap
	}
	return c.SetWLAN(ctx, &WLANSetCommand{APs: sections})
}
func (c *G5tsClient) StartMeshDeploy(ctx context.Context) error {
	if err := c.SetWLAN(ctx, &WLANSetCommand{ZTEMBB: &WLANMBBSet{MeshOnOff: portPtr(true), MeshRole: portPtr("controller"), MeshStart: portPtr(true)}}); err != nil {
		return err
	}
	deadline := time.Now().Add(meshDeployTimeout)
	for {
		if err := portSleep(ctx, meshPollInterval); err != nil {
			return err
		}
		report, err := c.WLANReport(ctx)
		if err != nil {
			return err
		}
		if report.MeshDeployingStatus != nil {
			switch *report.MeshDeployingStatus {
			case "success":
				return nil
			case "failure":
				return errors.New("mesh deployment failed")
			}
		}
		if !time.Now().Before(deadline) {
			return errors.New("timed out waiting for mesh deployment")
		}
	}
}
func (c *G5tsClient) StartWiFiMoving(ctx context.Context) (WiFiMovingInfo, error) {
	if err := c.SetWLAN(ctx, &WLANSetCommand{ZTEMBB: &WLANMBBSet{WiFiMoving: portPtr(true)}}); err != nil {
		return WiFiMovingInfo{}, err
	}
	deadline := time.Now().Add(wifiMovingTimeout)
	for {
		info, err := c.WiFiMovingInfo(ctx)
		if err != nil {
			return info, err
		}
		if info.WiFiMovingStatus != nil {
			switch *info.WiFiMovingStatus {
			case "wifi_moving_success":
				return info, nil
			case "wifi_moving_failed":
				return info, errors.New("Wi-Fi moving failed")
			}
		}
		if !time.Now().Before(deadline) {
			return info, errors.New("timed out waiting for Wi-Fi moving")
		}
		if err := portSleep(ctx, wifiMovingPollPeriod); err != nil {
			return info, err
		}
	}
}
func (c *G5tsClient) SetNFCWiFi(ctx context.Context, enabled bool, flag int64) error {
	switchValue := int64(0)
	if enabled {
		switchValue = 1
	}
	if err := callPortCommand(ctx, c, &NFCWiFiSetCommand{Switch: switchValue, Flag: flag}, nil); err != nil {
		return fmt.Errorf("failed to set NFC Wi-Fi: %w", err)
	}
	return nil
}
