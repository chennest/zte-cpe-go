package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	flqdDevicePageSize    = 64
	flqdPPPoEMoveMaxPolls = 90
)

var flqdPPPoEMovePollInterval = time.Second

// RouterStatus is returned by router_get_status and its no-auth subset.
type RouterStatus struct {
	CurrentWANStatus              *string        `json:"current_wan_status"`
	OPMSWANMode                   *string        `json:"opms_wan_mode"`
	OPMSWANAutoMode               *string        `json:"opms_wan_auto_mode"`
	MWANWANLAN1LinkState          *string        `json:"mwan_wanlan1_link_state"`
	MWANWANLAN1LinkMode           *string        `json:"mwan_wanlan1_link_mode"`
	MWANWANLAN1Status             *string        `json:"mwan_wanlan1_status"`
	MWANWANLAN1WANIPAddr          *string        `json:"mwan_wanlan1_wan_ipaddr"`
	MWANWANLAN1WANNetmask         *string        `json:"mwan_wanlan1_wan_netmask"`
	MWANWANLAN1WANGateway         *string        `json:"mwan_wanlan1_wan_gateway"`
	MWANWANLAN1PreferDNSAuto      *string        `json:"mwan_wanlan1_prefer_dns_auto"`
	MWANWANLAN1StandbyDNSAuto     *string        `json:"mwan_wanlan1_standby_dns_auto"`
	MWANWANLAN1IPv6WANIPAddr      *string        `json:"mwan_wanlan1_ipv6_wan_ipaddr"`
	MWANWANLAN1IPv6WANGateway     *string        `json:"mwan_wanlan1_ipv6_wan_gateway"`
	MWANWANLAN1IPv6PreferDNSAuto  *string        `json:"mwan_wanlan1_ipv6_prefer_dns_auto"`
	MWANWANLAN1IPv6StandbyDNSAuto *string        `json:"mwan_wanlan1_ipv6_standby_dns_auto"`
	MWANWANLAN1LinkupSpeed        *string        `json:"mwan_wanlan1_linkup_speed"`
	MWANWANLAN1LinkdownSpeed      *string        `json:"mwan_wanlan1_linkdown_speed"`
	TarKeylogResult               *string        `json:"tar_keylog_result"`
	TarKeylogName                 *string        `json:"tar_keylog_name"`
	TCPDumpRunning                *string        `json:"tcpdump_running"`
	ModemLogRunning               *string        `json:"modem_log_running"`
	Extra                         map[string]any `json:"-"`
}

func flqdStringFieldKinds(names ...string) map[string]flqdFieldKind {
	result := make(map[string]flqdFieldKind, len(names))
	for _, name := range names {
		result[name] = flqdStringField
	}
	return result
}

func (v *RouterStatus) UnmarshalJSON(data []byte) error {
	type plain RouterStatus
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds(
		"current_wan_status", "opms_wan_mode", "opms_wan_auto_mode", "mwan_wanlan1_link_state",
		"mwan_wanlan1_link_mode", "mwan_wanlan1_status", "mwan_wanlan1_wan_ipaddr",
		"mwan_wanlan1_wan_netmask", "mwan_wanlan1_wan_gateway", "mwan_wanlan1_prefer_dns_auto",
		"mwan_wanlan1_standby_dns_auto", "mwan_wanlan1_ipv6_wan_ipaddr", "mwan_wanlan1_ipv6_wan_gateway",
		"mwan_wanlan1_ipv6_prefer_dns_auto", "mwan_wanlan1_ipv6_standby_dns_auto",
		"mwan_wanlan1_linkup_speed", "mwan_wanlan1_linkdown_speed", "tar_keylog_result",
		"tar_keylog_name", "tcpdump_running", "modem_log_running"))
	if err != nil {
		return err
	}
	*v = RouterStatus(decoded)
	v.Extra = extra
	return nil
}
func (v RouterStatus) MarshalJSON() ([]byte, error) {
	type plain RouterStatus
	return flqdMarshalObject(plain(v), v.Extra)
}

type UserListNum struct {
	AccessTotalNum *int64         `json:"access_total_num"`
	LANNum         *int64         `json:"lan_num"`
	WirelessNum    *int64         `json:"wireless_num"`
	OfflineNum     *int64         `json:"offline_num"`
	GuestNum24G    *int64         `json:"guest_num_24g"`
	GuestNum5G     *int64         `json:"guest_num_5g"`
	GuestNum6G     *int64         `json:"guest_num_6g"`
	Extra          map[string]any `json:"-"`
}

func (v *UserListNum) UnmarshalJSON(data []byte) error {
	type plain UserListNum
	var decoded plain
	fields := make(map[string]flqdFieldKind)
	for _, name := range []string{"access_total_num", "lan_num", "wireless_num", "offline_num", "guest_num_24g", "guest_num_5g", "guest_num_6g"} {
		fields[name] = flqdIntField
	}
	extra, err := flqdUnmarshalObject(data, &decoded, fields)
	if err != nil {
		return err
	}
	*v = UserListNum(decoded)
	v.Extra = extra
	return nil
}
func (v UserListNum) MarshalJSON() ([]byte, error) {
	type plain UserListNum
	return flqdMarshalObject(plain(v), v.Extra)
}

type AccessDevice struct {
	MACAddress     *string        `json:"mac_address"`
	IPAddress      *string        `json:"ip_address"`
	IPv6Address    *string        `json:"ipv6_address"`
	Hostname       *string        `json:"hostname"`
	InterfaceType  *string        `json:"interface_type"`
	AddressSource  *string        `json:"address_source"`
	AccessTime     *string        `json:"access_time"`
	OfflineTime    *string        `json:"offline_time"`
	DurationTime   *int64         `json:"duration_time"`
	DHCPRemainTime *int64         `json:"dhcp_remain_time"`
	Vendor         *string        `json:"vendor"`
	DevType        *string        `json:"devtype"`
	IsSettedPCtrl  *bool          `json:"is_setted_pctrl"`
	Extra          map[string]any `json:"-"`
}

func (v *AccessDevice) UnmarshalJSON(data []byte) error {
	type plain AccessDevice
	var decoded plain
	fields := flqdStringFieldKinds("mac_address", "ip_address", "ipv6_address", "hostname", "interface_type", "address_source", "access_time", "offline_time", "vendor", "devtype")
	fields["duration_time"] = flqdIntField
	fields["dhcp_remain_time"] = flqdIntField
	fields["is_setted_pctrl"] = flqdBoolField
	extra, err := flqdUnmarshalObject(data, &decoded, fields)
	if err != nil {
		return err
	}
	*v = AccessDevice(decoded)
	v.Extra = extra
	return nil
}
func (v AccessDevice) MarshalJSON() ([]byte, error) {
	type plain AccessDevice
	return flqdMarshalObject(plain(v), v.Extra)
}

type ARPEntry struct {
	IP     *string        `json:"ip"`
	MAC    *string        `json:"mac"`
	HWType *string        `json:"hw_type"`
	Flags  *string        `json:"flags"`
	Mask   *string        `json:"mask"`
	Device *string        `json:"device"`
	Extra  map[string]any `json:"-"`
}

func (v *ARPEntry) UnmarshalJSON(data []byte) error {
	type plain ARPEntry
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("ip", "mac", "hw_type", "flags", "mask", "device"))
	if err != nil {
		return err
	}
	*v = ARPEntry(decoded)
	v.Extra = extra
	return nil
}
func (v ARPEntry) MarshalJSON() ([]byte, error) {
	type plain ARPEntry
	return flqdMarshalObject(plain(v), v.Extra)
}

type HostnameOverride struct {
	MAC      *string        `json:"mac"`
	Hostname *string        `json:"hostname"`
	Extra    map[string]any `json:"-"`
}

func (v *HostnameOverride) UnmarshalJSON(data []byte) error {
	type plain HostnameOverride
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("mac", "hostname"))
	if err != nil {
		return err
	}
	*v = HostnameOverride(decoded)
	v.Extra = extra
	return nil
}
func (v HostnameOverride) MarshalJSON() ([]byte, error) {
	type plain HostnameOverride
	return flqdMarshalObject(plain(v), v.Extra)
}

type WANModePara struct {
	OPMSWANMode       *string        `json:"opms_wan_mode"`
	ErrorCode         *string        `json:"error_code"`
	PPPoEWANModeInfo  PPPoEWANInfo   `json:"pppoe_wan_mode_info"`
	StaticWANModeInfo StaticWANInfo  `json:"static_wan_mode_info"`
	PPPoEMoveInfo     PPPoEMoveInfo  `json:"pppoe_move_info"`
	BridgeWANModeInfo map[string]any `json:"bridge_wan_mode_info"`
	Extra             map[string]any `json:"-"`
}

func (v *WANModePara) UnmarshalJSON(data []byte) error {
	type plain WANModePara
	var decoded plain
	fields := flqdStringFieldKinds("opms_wan_mode", "error_code")
	for _, name := range []string{"pppoe_wan_mode_info", "static_wan_mode_info", "pppoe_move_info", "bridge_wan_mode_info"} {
		fields[name] = flqdRawField
	}
	extra, err := flqdUnmarshalObject(data, &decoded, fields)
	if err != nil {
		return err
	}
	*v = WANModePara(decoded)
	v.Extra = extra
	if v.BridgeWANModeInfo == nil {
		v.BridgeWANModeInfo = map[string]any{}
	}
	return nil
}
func (v WANModePara) MarshalJSON() ([]byte, error) {
	type plain WANModePara
	if v.BridgeWANModeInfo == nil {
		v.BridgeWANModeInfo = map[string]any{}
	}
	return flqdMarshalObject(plain(v), v.Extra)
}

type PPPoEWANInfo struct {
	Username        *string        `json:"username"`
	Password        *string        `json:"password"`
	PPPoEVLANSwitch *string        `json:"pppoe_vlan_switch"`
	PPPoEVLANID     *string        `json:"pppoe_vlan_id"`
	PPPoEVLANMode   *string        `json:"pppoe_vlan_mode"`
	Keepalive       *string        `json:"keepalive"`
	Extra           map[string]any `json:"-"`
}

func (v *PPPoEWANInfo) UnmarshalJSON(data []byte) error {
	type plain PPPoEWANInfo
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("username", "password", "pppoe_vlan_switch", "pppoe_vlan_id", "pppoe_vlan_mode", "keepalive"))
	if err != nil {
		return err
	}
	*v = PPPoEWANInfo(decoded)
	v.Extra = extra
	return nil
}
func (v PPPoEWANInfo) MarshalJSON() ([]byte, error) {
	type plain PPPoEWANInfo
	return flqdMarshalObject(plain(v), v.Extra)
}

type StaticWANInfo struct {
	IPAddr  *string `json:"ipaddr"`
	Netmask *string `json:"netmask"`
	Gateway *string `json:"gateway"`
	PreDNS  *string `json:"predns"`
	StbDNS  *string `json:"stbdns"`
}

func (v *StaticWANInfo) UnmarshalJSON(data []byte) error {
	type plain StaticWANInfo
	var decoded plain
	_, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("ipaddr", "netmask", "gateway", "predns", "stbdns"))
	if err != nil {
		return err
	}
	*v = StaticWANInfo(decoded)
	return nil
}

type PPPoEMoveInfo struct {
	PPPoEMoveStatus   *string `json:"pppoe_move_status"`
	PPPoEMoveUsername *string `json:"pppoe_move_username"`
	PPPoEMovePassword *string `json:"pppoe_move_password"`
}

func (v *PPPoEMoveInfo) UnmarshalJSON(data []byte) error {
	type plain PPPoEMoveInfo
	var decoded plain
	_, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("pppoe_move_status", "pppoe_move_username", "pppoe_move_password"))
	if err != nil {
		return err
	}
	*v = PPPoEMoveInfo(decoded)
	return nil
}

type RouterDHCPConfig struct {
	LANNetmask *string        `json:"lan_netmask"`
	Ignore     *string        `json:"ignore"`
	ZTEStart   *string        `json:"zte_start"`
	ZTEEnd     *string        `json:"zte_end"`
	Leasetime  *string        `json:"leasetime"`
	Extra      map[string]any `json:"-"`
}

func (v *RouterDHCPConfig) UnmarshalJSON(data []byte) error {
	type plain RouterDHCPConfig
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("lan_netmask", "ignore", "zte_start", "zte_end", "leasetime"))
	if err != nil {
		return err
	}
	*v = RouterDHCPConfig(decoded)
	v.Extra = extra
	return nil
}
func (v RouterDHCPConfig) MarshalJSON() ([]byte, error) {
	type plain RouterDHCPConfig
	return flqdMarshalObject(plain(v), v.Extra)
}

type RouterNetworkConfig struct {
	LANIPAddr        *string        `json:"lan_ipaddr"`
	MTU              *string        `json:"mtu"`
	MSS              *string        `json:"mss"`
	CableOPMSWANMode *string        `json:"cable_opms_wan_mode"`
	MACIPBondEnable  *bool          `json:"mac_ip_bond_enable"`
	Extra            map[string]any `json:"-"`
}

func (v *RouterNetworkConfig) UnmarshalJSON(data []byte) error {
	type plain RouterNetworkConfig
	var decoded plain
	fields := flqdStringFieldKinds("lan_ipaddr", "mtu", "mss", "cable_opms_wan_mode")
	fields["mac_ip_bond_enable"] = flqdBoolField
	extra, err := flqdUnmarshalObject(data, &decoded, fields)
	if err != nil {
		return err
	}
	*v = RouterNetworkConfig(decoded)
	v.Extra = extra
	return nil
}
func (v RouterNetworkConfig) MarshalJSON() ([]byte, error) {
	type plain RouterNetworkConfig
	return flqdMarshalObject(plain(v), v.Extra)
}

type NetworkLANConfig struct {
	IPAddr  *string        `json:"ipaddr"`
	Netmask *string        `json:"netmask"`
	Extra   map[string]any `json:"-"`
}

func (v *NetworkLANConfig) UnmarshalJSON(data []byte) error {
	type plain NetworkLANConfig
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("ipaddr", "netmask"))
	if err != nil {
		return err
	}
	*v = NetworkLANConfig(decoded)
	v.Extra = extra
	return nil
}
func (v NetworkLANConfig) MarshalJSON() ([]byte, error) {
	type plain NetworkLANConfig
	return flqdMarshalObject(plain(v), v.Extra)
}

type DHCPLANConfig struct {
	Ignore *string        `json:"ignore"`
	Extra  map[string]any `json:"-"`
}

func (v *DHCPLANConfig) UnmarshalJSON(data []byte) error {
	type plain DHCPLANConfig
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("ignore"))
	if err != nil {
		return err
	}
	*v = DHCPLANConfig(decoded)
	v.Extra = extra
	return nil
}
func (v DHCPLANConfig) MarshalJSON() ([]byte, error) {
	type plain DHCPLANConfig
	return flqdMarshalObject(plain(v), v.Extra)
}

type LANSettings struct {
	IPAddress   string `json:"ip_address"`
	SubnetMask  string `json:"subnet_mask"`
	DHCPEnabled bool   `json:"dhcp_enabled"`
	DHCPStart   string `json:"dhcp_start"`
	DHCPEnd     string `json:"dhcp_end"`
	LeaseHours  uint32 `json:"lease_hours"`
}

type WANMTU struct {
	MTU uint32 `json:"mtu"`
	MSS uint32 `json:"mss"`
}

type StaticLease struct {
	Section string         `json:"section"`
	Name    *string        `json:"name"`
	MAC     *string        `json:"mac"`
	IP      *string        `json:"ip"`
	Extra   map[string]any `json:"-"`
}

func (v *StaticLease) UnmarshalJSON(data []byte) error {
	type plain StaticLease
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds("name", "mac", "ip"))
	if err != nil {
		return err
	}
	*v = StaticLease(decoded)
	v.Extra = extra
	return nil
}
func (v StaticLease) MarshalJSON() ([]byte, error) {
	type plain StaticLease
	return flqdMarshalObject(plain(v), v.Extra)
}

type CableMode string

const (
	CableModeDHCP   CableMode = "DHCP"
	CableModeStatic CableMode = "STATIC"
	CableModePPPoE  CableMode = "PPPOE"
)

func (m CableMode) String() string { return string(m) }
func ParseCableMode(value string) (CableMode, bool) {
	switch strings.ToUpper(value) {
	case "DHCP":
		return CableModeDHCP, true
	case "STATIC":
		return CableModeStatic, true
	case "PPPOE":
		return CableModePPPoE, true
	default:
		return "", false
	}
}

type WANSource string

const (
	WANSourceMobile WANSource = "mobile"
	WANSourceBridge WANSource = "bridge"
	WANSourceAuto   WANSource = "auto"
	WANSourceCable  WANSource = "cable"
)

type PPPoECredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func flqdDecodeLenientList[T any](data json.RawMessage, field string) ([]T, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, err
	}
	raw, ok := object[field]
	if !ok || string(raw) == "null" || string(raw) == `""` {
		return []T{}, nil
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" || trimmed == `""` {
		return []T{}, nil
	}
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, fmt.Errorf("expected array, got %s", trimmed)
	}
	var result []T
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	if result == nil {
		result = []T{}
	}
	return result, nil
}

type flqdDevicePage struct{ start, end uint32 }

func flqdDevicePages(total int64) []flqdDevicePage {
	if total <= 0 || uint64(total) > uint64(^uint32(0)) {
		return []flqdDevicePage{}
	}
	count := (uint64(total)-1)/flqdDevicePageSize + 1
	pages := make([]flqdDevicePage, 0, count)
	for page := uint64(0); page < count; page++ {
		pages = append(pages, flqdDevicePage{start: uint32(page*flqdDevicePageSize + 1), end: uint32((page + 1) * flqdDevicePageSize)})
	}
	return pages
}

func flqdDHCPLeaseHours(lease *string) uint32 {
	if lease == nil {
		return 24
	}
	seconds, err := strconv.ParseUint(strings.TrimSpace(*lease), 10, 64)
	if err != nil {
		return 24
	}
	return uint32(seconds / 3600)
}

type RouterGetStatusNoAuthCommand struct{}

func (c *RouterGetStatusNoAuthCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterGetStatusNoAuthCommand) Method() string      { return "router_get_status_no_auth" }
func (c *RouterGetStatusNoAuthCommand) Authenticated() bool { return false }

type RouterWirelessAccessListCommand struct {
	StartID uint32 `json:"start_id"`
	EndID   uint32 `json:"end_id"`
}

func (c *RouterWirelessAccessListCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterWirelessAccessListCommand) Method() string      { return "router_wireless_access_list" }
func (c *RouterWirelessAccessListCommand) Authenticated() bool { return true }

type RouterOfflineListCommand struct {
	StartID uint32 `json:"start_id"`
	EndID   uint32 `json:"end_id"`
}

func (c *RouterOfflineListCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterOfflineListCommand) Method() string      { return "router_offline_list" }
func (c *RouterOfflineListCommand) Authenticated() bool { return true }

type RouterDeleteOfflineByMACCommand struct {
	MACAddress string `json:"mac_address"`
}

func (c *RouterDeleteOfflineByMACCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterDeleteOfflineByMACCommand) Method() string      { return "router_delete_offline_by_mac" }
func (c *RouterDeleteOfflineByMACCommand) Authenticated() bool { return true }

type RouterGetARPTableCommand struct{}

func (c *RouterGetARPTableCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterGetARPTableCommand) Method() string      { return "router_get_arptable" }
func (c *RouterGetARPTableCommand) Authenticated() bool { return true }

type RouterGetModifiedLANHostnameCommand struct{}

func (c *RouterGetModifiedLANHostnameCommand) Module() string { return "zwrt_router.api" }
func (c *RouterGetModifiedLANHostnameCommand) Method() string {
	return "router_get_modified_lan_hostname"
}
func (c *RouterGetModifiedLANHostnameCommand) Authenticated() bool { return true }

type RouterModifyLANHostnameCommand struct {
	MAC      string `json:"mac"`
	Hostname string `json:"hostname"`
}

func (c *RouterModifyLANHostnameCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterModifyLANHostnameCommand) Method() string      { return "router_modify_lan_hostname" }
func (c *RouterModifyLANHostnameCommand) Authenticated() bool { return true }

type RouterSetLANParaCommand struct {
	IPAddr    string  `json:"ipaddr"`
	Netmask   string  `json:"netmask"`
	Ignore    int     `json:"ignore"`
	ZTEStart  *string `json:"zte_start,omitempty"`
	ZTEEnd    *string `json:"zte_end,omitempty"`
	Leasetime *string `json:"leasetime,omitempty"`
}

func (c *RouterSetLANParaCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetLANParaCommand) Method() string      { return "router_set_lan_para" }
func (c *RouterSetLANParaCommand) Authenticated() bool { return true }

type RouterSetWANMTUCommand struct {
	MTU uint32 `json:"mtu"`
	MSS uint32 `json:"mss"`
}

func (c *RouterSetWANMTUCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetWANMTUCommand) Method() string      { return "router_set_wan_mtu" }
func (c *RouterSetWANMTUCommand) Authenticated() bool { return true }

type RouterSetDHCPModeCommand struct{}

func (c *RouterSetDHCPModeCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetDHCPModeCommand) Method() string      { return "router_set_dhcp_mode" }
func (c *RouterSetDHCPModeCommand) Authenticated() bool { return true }

type RouterSetStaticModeCommand struct {
	IPAddr  string `json:"ipaddr"`
	Netmask string `json:"netmask"`
	Gateway string `json:"gateway"`
	PreDNS  string `json:"predns"`
	StbDNS  string `json:"stbdns"`
}

func (c *RouterSetStaticModeCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetStaticModeCommand) Method() string      { return "router_set_static_mode" }
func (c *RouterSetStaticModeCommand) Authenticated() bool { return true }

type RouterSetPPPoEModeCommand struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (c *RouterSetPPPoEModeCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetPPPoEModeCommand) Method() string      { return "router_set_pppoe_mode" }
func (c *RouterSetPPPoEModeCommand) Authenticated() bool { return true }

type RouterSetPPPoEInfoMoveCommand struct{}

func (c *RouterSetPPPoEInfoMoveCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetPPPoEInfoMoveCommand) Method() string      { return "router_set_pppoe_info_move" }
func (c *RouterSetPPPoEInfoMoveCommand) Authenticated() bool { return true }

type RouterSetCableParamBakCommand struct {
	CableMode       string  `json:"cable_mode"`
	PPPoEUserName   *string `json:"pppoe_user_name,omitempty"`
	PPPoEUserPasswd *string `json:"pppoe_user_passwd,omitempty"`
	IPAddr          *string `json:"ipaddr,omitempty"`
	Netmask         *string `json:"netmask,omitempty"`
	Gateway         *string `json:"gateway,omitempty"`
	PreDNS          *string `json:"predns,omitempty"`
	StbDNS          *string `json:"stbdns,omitempty"`
}

func (c *RouterSetCableParamBakCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetCableParamBakCommand) Method() string      { return "router_set_cable_param_bak" }
func (c *RouterSetCableParamBakCommand) Authenticated() bool { return true }

type RouterGetWANModeParaCommand struct{}

func (c *RouterGetWANModeParaCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterGetWANModeParaCommand) Method() string      { return "router_get_wan_mode_para" }
func (c *RouterGetWANModeParaCommand) Authenticated() bool { return true }

type RouterSetWANModeCommand struct {
	OPMSWANMode string `json:"opms_wan_mode"`
}

func (c *RouterSetWANModeCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetWANModeCommand) Method() string      { return "router_set_wan_mode" }
func (c *RouterSetWANModeCommand) Authenticated() bool { return true }

type RouterAddMACIPBindCommand struct {
	Action string `json:"action"`
	MAC    string `json:"mac"`
	IP     string `json:"ip"`
	Name   string `json:"name"`
	Enable int    `json:"enable"`
}

func (c *RouterAddMACIPBindCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterAddMACIPBindCommand) Method() string      { return "router_set_mac_ip_bind" }
func (c *RouterAddMACIPBindCommand) Authenticated() bool { return true }

type RouterDeleteMACIPBindsCommand struct {
	Action    string   `json:"action"`
	SectionID []string `json:"section_id"`
}

func (c *RouterDeleteMACIPBindsCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterDeleteMACIPBindsCommand) Method() string      { return "router_set_mac_ip_bind" }
func (c *RouterDeleteMACIPBindsCommand) Authenticated() bool { return true }

type RouterSetMACIPBondSwitchCommand struct {
	MACIPBondEnable int `json:"mac_ip_bond_enable"`
}

func (c *RouterSetMACIPBondSwitchCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetMACIPBondSwitchCommand) Method() string      { return "router_set_mac_ip_bond_switch" }
func (c *RouterSetMACIPBondSwitchCommand) Authenticated() bool { return true }

type RouterUCIGetTypeCommand struct {
	Config      string `json:"config"`
	SectionType string `json:"type"`
	Filter      any    `json:"match,omitempty"`
}

func (c *RouterUCIGetTypeCommand) Module() string      { return "uci" }
func (c *RouterUCIGetTypeCommand) Method() string      { return "get" }
func (c *RouterUCIGetTypeCommand) Authenticated() bool { return true }

func flqdLANSend(ctx context.Context, client *G5tsClient, command UbusCommand, action string) error {
	if _, err := client.sendCommand(ctx, command); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

func flqdLANCall(ctx context.Context, client *G5tsClient, command UbusCommand, out any, action string) error {
	if err := client.call(ctx, command.Module(), command.Method(), command, out); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

func (c *G5tsClient) LANRouterStatus(ctx context.Context) (RouterStatus, error) {
	var result RouterStatus
	err := flqdLANCall(ctx, c, &GetRouterStatusCommand{}, &result, "failed to get router status")
	return result, err
}

func (c *G5tsClient) LANRouterStatusNoAuth(ctx context.Context) (RouterStatus, error) {
	var result RouterStatus
	command := &RouterGetStatusNoAuthCommand{}
	data, err := c.sendCommandWithSession(ctx, nullSession, command)
	if err != nil {
		return result, fmt.Errorf("failed to get router status: %w", err)
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, fmt.Errorf("failed to get router status: %w", err)
	}
	return result, nil
}

func (c *G5tsClient) LANUserCount(ctx context.Context) (UserListNum, error) {
	var result UserListNum
	err := flqdLANCall(ctx, c, &GetUserListNumCommand{}, &result, "failed to get device counts")
	return result, err
}

func (c *G5tsClient) LANCableDevices(ctx context.Context) ([]AccessDevice, error) {
	data, err := c.raw(ctx, "zwrt_router.api", "router_lan_access_list", &GetLanAccessListCommand{})
	if err != nil {
		return nil, fmt.Errorf("failed to get LAN devices: %w", err)
	}
	result, err := flqdDecodeLenientList[AccessDevice](data, "lan_access_list_info")
	if err != nil {
		return nil, fmt.Errorf("failed to get LAN devices: %w", err)
	}
	return result, nil
}

func (c *G5tsClient) LANWirelessDevices(ctx context.Context) ([]AccessDevice, error) {
	count, err := c.LANUserCount(ctx)
	if err != nil {
		return nil, err
	}
	var total int64
	if count.AccessTotalNum != nil {
		total = *count.AccessTotalNum
	}
	devices := []AccessDevice{}
	for _, page := range flqdDevicePages(total) {
		data, err := c.raw(ctx, "zwrt_router.api", "router_wireless_access_list", &RouterWirelessAccessListCommand{StartID: page.start, EndID: page.end})
		if err != nil {
			return nil, fmt.Errorf("failed to get Wi-Fi devices: %w", err)
		}
		list, err := flqdDecodeLenientList[AccessDevice](data, "wireless_access_list_info")
		if err != nil {
			return nil, fmt.Errorf("failed to get Wi-Fi devices: %w", err)
		}
		devices = append(devices, list...)
	}
	return devices, nil
}

func (c *G5tsClient) LANOfflineDevices(ctx context.Context) ([]AccessDevice, error) {
	count, err := c.LANUserCount(ctx)
	if err != nil {
		return nil, err
	}
	var total int64
	if count.OfflineNum != nil {
		total = *count.OfflineNum
	}
	devices := []AccessDevice{}
	for _, page := range flqdDevicePages(total) {
		data, err := c.raw(ctx, "zwrt_router.api", "router_offline_list", &RouterOfflineListCommand{StartID: page.start, EndID: page.end})
		if err != nil {
			return nil, fmt.Errorf("failed to get offline devices: %w", err)
		}
		list, err := flqdDecodeLenientList[AccessDevice](data, "offline_list_info")
		if err != nil {
			return nil, fmt.Errorf("failed to get offline devices: %w", err)
		}
		devices = append(devices, list...)
	}
	return devices, nil
}

func (c *G5tsClient) LANDeleteOfflineDevice(ctx context.Context, mac string) error {
	return flqdLANSend(ctx, c, &RouterDeleteOfflineByMACCommand{MACAddress: mac}, "failed to delete offline device")
}

func (c *G5tsClient) LANARPTable(ctx context.Context) ([]ARPEntry, error) {
	data, err := c.raw(ctx, "zwrt_router.api", "router_get_arptable", &RouterGetARPTableCommand{})
	if err != nil {
		return nil, fmt.Errorf("failed to get ARP table: %w", err)
	}
	result, err := flqdDecodeLenientList[ARPEntry](data, "arptable")
	if err != nil {
		return nil, fmt.Errorf("failed to get ARP table: %w", err)
	}
	return result, nil
}

func (c *G5tsClient) LANHostnameOverrides(ctx context.Context) ([]HostnameOverride, error) {
	data, err := c.raw(ctx, "zwrt_router.api", "router_get_modified_lan_hostname", &RouterGetModifiedLANHostnameCommand{})
	if err != nil {
		return nil, fmt.Errorf("failed to get modified hostnames: %w", err)
	}
	result, err := flqdDecodeLenientList[HostnameOverride](data, "devices")
	if err != nil {
		return nil, fmt.Errorf("failed to get modified hostnames: %w", err)
	}
	return result, nil
}

func (c *G5tsClient) LANSetHostname(ctx context.Context, mac, hostname string) error {
	return flqdLANSend(ctx, c, &RouterModifyLANHostnameCommand{MAC: mac, Hostname: hostname}, "failed to set hostname")
}

func (c *G5tsClient) LANUCIRouterDHCP(ctx context.Context) (RouterDHCPConfig, error) {
	return flqdReadUCISection[RouterDHCPConfig](ctx, c, "zwrt_router", "dhcp")
}
func (c *G5tsClient) LANUCIRouterNetwork(ctx context.Context) (RouterNetworkConfig, error) {
	return flqdReadUCISection[RouterNetworkConfig](ctx, c, "zwrt_router", "network")
}
func (c *G5tsClient) LANUCINetworkLAN(ctx context.Context) (NetworkLANConfig, error) {
	return flqdReadUCISection[NetworkLANConfig](ctx, c, "network", "lan")
}
func (c *G5tsClient) LANUCIDHCPLAN(ctx context.Context) (DHCPLANConfig, error) {
	return flqdReadUCISection[DHCPLANConfig](ctx, c, "dhcp", "lan")
}

func (c *G5tsClient) LANSettings(ctx context.Context) (LANSettings, error) {
	dhcp, err := c.LANUCIRouterDHCP(ctx)
	if err != nil {
		return LANSettings{}, fmt.Errorf("failed to get DHCP settings: %w", err)
	}
	network, err := c.LANUCIRouterNetwork(ctx)
	if err != nil {
		return LANSettings{}, fmt.Errorf("failed to get LAN settings: %w", err)
	}
	return LANSettings{IPAddress: flqdStringValue(network.LANIPAddr), SubnetMask: flqdStringValue(dhcp.LANNetmask),
		DHCPEnabled: dhcp.Ignore != nil && *dhcp.Ignore == "0", DHCPStart: flqdStringValue(dhcp.ZTEStart),
		DHCPEnd: flqdStringValue(dhcp.ZTEEnd), LeaseHours: flqdDHCPLeaseHours(dhcp.Leasetime)}, nil
}

// LANSetSettings applies LAN/DHCP settings. The router restarts its LAN.
func (c *G5tsClient) LANSetSettings(ctx context.Context, settings *LANSettings) error {
	command := &RouterSetLANParaCommand{IPAddr: settings.IPAddress, Netmask: settings.SubnetMask}
	if settings.DHCPEnabled {
		command.Ignore = 0
		command.ZTEStart = &settings.DHCPStart
		command.ZTEEnd = &settings.DHCPEnd
		lease := strconv.FormatUint(uint64(settings.LeaseHours)*3600, 10)
		command.Leasetime = &lease
	} else {
		command.Ignore = 1
	}
	return flqdLANSend(ctx, c, command, "failed to set LAN settings")
}

func flqdWANNumber(value *string, fallback uint32) uint32 {
	if value != nil {
		parsed, err := strconv.ParseUint(strings.TrimSpace(*value), 10, 32)
		if err == nil {
			return uint32(parsed)
		}
	}
	return fallback
}

func (c *G5tsClient) LANWANMTU(ctx context.Context) (WANMTU, error) {
	network, err := c.LANUCIRouterNetwork(ctx)
	if err != nil {
		return WANMTU{}, fmt.Errorf("failed to get MTU: %w", err)
	}
	return WANMTU{MTU: flqdWANNumber(network.MTU, 1500), MSS: flqdWANNumber(network.MSS, 1460)}, nil
}

func (c *G5tsClient) LANSetWANMTU(ctx context.Context, value WANMTU) error {
	return flqdLANSend(ctx, c, &RouterSetWANMTUCommand{MTU: value.MTU, MSS: value.MSS}, "failed to set MTU/MSS")
}

func (c *G5tsClient) LANWANModePara(ctx context.Context) (WANModePara, error) {
	var result WANModePara
	if err := flqdLANCall(ctx, c, &RouterGetWANModeParaCommand{}, &result, "failed to get WAN mode parameters"); err != nil {
		return result, err
	}
	if result.PPPoEWANModeInfo.Password != nil {
		password, err := flqdDecryptBase64(c, *result.PPPoEWANModeInfo.Password)
		if err != nil {
			return result, err
		}
		result.PPPoEWANModeInfo.Password = &password
	}
	if result.PPPoEMoveInfo.PPPoEMovePassword != nil {
		password, err := flqdDecryptBase64(c, *result.PPPoEMoveInfo.PPPoEMovePassword)
		if err != nil {
			return result, err
		}
		result.PPPoEMoveInfo.PPPoEMovePassword = &password
	}
	return result, nil
}

func (c *G5tsClient) LANCableMode(ctx context.Context) (*CableMode, error) {
	network, err := c.LANUCIRouterNetwork(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get cable WAN mode: %w", err)
	}
	if network.CableOPMSWANMode == nil {
		return nil, nil
	}
	mode, ok := ParseCableMode(*network.CableOPMSWANMode)
	if !ok {
		return nil, nil
	}
	return &mode, nil
}

func (c *G5tsClient) LANSetWANSource(ctx context.Context, source WANSource) error {
	mode := ""
	switch source {
	case WANSourceMobile:
		mode = "PPP"
	case WANSourceBridge:
		mode = "LTE_BRIDGE"
	case WANSourceAuto:
		mode = "AUTO"
	case WANSourceCable:
		cable, err := c.LANCableMode(ctx)
		if err != nil {
			return err
		}
		selected := CableModeDHCP
		if cable != nil {
			selected = *cable
		}
		if err := flqdLANSend(ctx, c, &RouterSetCableParamBakCommand{CableMode: selected.String()}, "failed to store cable WAN mode"); err != nil {
			return err
		}
		mode = selected.String()
	}
	return flqdLANSend(ctx, c, &RouterSetWANModeCommand{OPMSWANMode: mode}, "failed to set WAN mode")
}

// LANCableActive reports whether cable settings should be applied immediately.
func (c *G5tsClient) LANCableActive(ctx context.Context) (bool, error) {
	var result WANModePara
	if err := flqdLANCall(ctx, c, &RouterGetWANModeParaCommand{}, &result, "failed to get WAN mode"); err != nil {
		return false, err
	}
	return result.OPMSWANMode == nil || *result.OPMSWANMode != "PPP", nil
}

func (c *G5tsClient) LANSetCableDHCP(ctx context.Context) error {
	active, err := c.LANCableActive(ctx)
	if err != nil {
		return err
	}
	if err := flqdLANSend(ctx, c, &RouterSetCableParamBakCommand{CableMode: CableModeDHCP.String()}, "failed to store cable WAN settings"); err != nil {
		return err
	}
	if active {
		return flqdLANSend(ctx, c, &RouterSetDHCPModeCommand{}, "failed to set DHCP mode")
	}
	return nil
}

func (c *G5tsClient) LANSetCableStatic(ctx context.Context, settings *StaticWANInfo) error {
	active, err := c.LANCableActive(ctx)
	if err != nil {
		return err
	}
	ip, mask, gateway := flqdStringValue(settings.IPAddr), flqdStringValue(settings.Netmask), flqdStringValue(settings.Gateway)
	primary, secondary := flqdStringValue(settings.PreDNS), flqdStringValue(settings.StbDNS)
	backup := &RouterSetCableParamBakCommand{CableMode: CableModeStatic.String(), IPAddr: &ip, Netmask: &mask, Gateway: &gateway, PreDNS: &primary, StbDNS: &secondary}
	if err := flqdLANSend(ctx, c, backup, "failed to store cable WAN settings"); err != nil {
		return err
	}
	if active {
		return flqdLANSend(ctx, c, &RouterSetStaticModeCommand{IPAddr: ip, Netmask: mask, Gateway: gateway, PreDNS: primary, StbDNS: secondary}, "failed to set static mode")
	}
	return nil
}

func (c *G5tsClient) LANSetCablePPPoE(ctx context.Context, credentials *PPPoECredentials) error {
	active, err := c.LANCableActive(ctx)
	if err != nil {
		return err
	}
	backupPassword, err := flqdEncryptBase64(c, credentials.Password)
	if err != nil {
		return err
	}
	backup := &RouterSetCableParamBakCommand{CableMode: CableModePPPoE.String(), PPPoEUserName: &credentials.Username, PPPoEUserPasswd: &backupPassword}
	if err := flqdLANSend(ctx, c, backup, "failed to store cable WAN settings"); err != nil {
		return err
	}
	if active {
		password, err := flqdEncryptBase64(c, credentials.Password)
		if err != nil {
			return err
		}
		return flqdLANSend(ctx, c, &RouterSetPPPoEModeCommand{Username: credentials.Username, Password: password}, "failed to set PPPoE mode")
	}
	return nil
}

// LANPPPoEMove reads credentials from an old router, polling up to 90 times.
func (c *G5tsClient) LANPPPoEMove(ctx context.Context) (PPPoECredentials, error) {
	if err := flqdLANSend(ctx, c, &RouterSetPPPoEInfoMoveCommand{}, "failed to start PPPoE credential transfer"); err != nil {
		return PPPoECredentials{}, err
	}
	for attempt := 0; attempt < flqdPPPoEMoveMaxPolls; attempt++ {
		timer := time.NewTimer(flqdPPPoEMovePollInterval)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return PPPoECredentials{}, ctx.Err()
		case <-timer.C:
		}
		parameters, err := c.LANWANModePara(ctx)
		if err != nil {
			return PPPoECredentials{}, err
		}
		if parameters.PPPoEMoveInfo.PPPoEMoveStatus == nil {
			continue
		}
		switch *parameters.PPPoEMoveInfo.PPPoEMoveStatus {
		case "1":
			return PPPoECredentials{Username: flqdStringValue(parameters.PPPoEMoveInfo.PPPoEMoveUsername), Password: flqdStringValue(parameters.PPPoEMoveInfo.PPPoEMovePassword)}, nil
		case "0":
			return PPPoECredentials{}, fmt.Errorf("router could not obtain PPPoE credentials")
		}
	}
	return PPPoECredentials{}, fmt.Errorf("timed out waiting for PPPoE credentials")
}

func (c *G5tsClient) LANStaticLeases(ctx context.Context) ([]StaticLease, error) {
	sections, err := flqdReadUCISections[StaticLease](ctx, c, "dhcp", "host", nil)
	if err != nil {
		return nil, err
	}
	leases := make([]StaticLease, 0, len(sections))
	for _, section := range sections {
		lease := section.Value
		lease.Section = section.Name
		leases = append(leases, lease)
	}
	return leases, nil
}

func (c *G5tsClient) LANAddStaticLease(ctx context.Context, mac, ip string) error {
	command := &RouterAddMACIPBindCommand{Action: "add", MAC: mac, IP: ip, Name: "", Enable: 1}
	return flqdLANSend(ctx, c, command, "failed to add static lease")
}

func (c *G5tsClient) LANDeleteStaticLeases(ctx context.Context, sections []string) error {
	if len(sections) == 0 {
		return nil
	}
	return flqdLANSend(ctx, c, &RouterDeleteMACIPBindsCommand{Action: "delete", SectionID: append([]string(nil), sections...)}, "failed to delete static leases")
}

func (c *G5tsClient) LANMACIPBindingEnabled(ctx context.Context) (bool, error) {
	network, err := c.LANUCIRouterNetwork(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to get MAC/IP binding: %w", err)
	}
	return network.MACIPBondEnable != nil && *network.MACIPBondEnable, nil
}

func (c *G5tsClient) LANSetMACIPBinding(ctx context.Context, enabled bool) error {
	command := &RouterSetMACIPBondSwitchCommand{MACIPBondEnable: flqdZeroOne(enabled)}
	return flqdLANSend(ctx, c, command, "failed to set MAC/IP binding")
}
