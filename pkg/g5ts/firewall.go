package g5ts

import (
	"context"
	"fmt"
)

// FirewallConfig is UCI zwrt_router.firewall.
type FirewallConfig struct {
	PortForwardEnable     *bool          `json:"portforward_enable"`
	PortMappingEnable     *bool          `json:"portmapping_enable"`
	MACIPPortFilterEnable *bool          `json:"macipport_filter_enable"`
	MACIPPortFilterPolicy *string        `json:"macipport_filter_policy"`
	NATEnable             *bool          `json:"nat_enable"`
	DMZEnable             *bool          `json:"dmz_enable"`
	DMZIP                 *string        `json:"dmz_ip"`
	RemoteWebAccessEnable *bool          `json:"remote_web_access_enable"`
	WANPingEnable         *bool          `json:"wan_ping_enable"`
	Extra                 map[string]any `json:"-"`
}

var flqdFirewallConfigFields = map[string]flqdFieldKind{
	"portforward_enable": flqdBoolField, "portmapping_enable": flqdBoolField,
	"macipport_filter_enable": flqdBoolField, "macipport_filter_policy": flqdStringField,
	"nat_enable": flqdBoolField, "dmz_enable": flqdBoolField, "dmz_ip": flqdStringField,
	"remote_web_access_enable": flqdBoolField, "wan_ping_enable": flqdBoolField,
}

func (v *FirewallConfig) UnmarshalJSON(data []byte) error {
	type plain FirewallConfig
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdFirewallConfigFields)
	if err != nil {
		return err
	}
	*v = FirewallConfig(decoded)
	v.Extra = extra
	return nil
}

func (v FirewallConfig) MarshalJSON() ([]byte, error) {
	type plain FirewallConfig
	return flqdMarshalObject(plain(v), v.Extra)
}

// ALGConfig is UCI zwrt_router.alg.
type ALGConfig struct {
	ALGSIPEnable *bool          `json:"alg_sip_enable"`
	Extra        map[string]any `json:"-"`
}

func (v *ALGConfig) UnmarshalJSON(data []byte) error {
	type plain ALGConfig
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, map[string]flqdFieldKind{"alg_sip_enable": flqdBoolField})
	if err != nil {
		return err
	}
	*v = ALGConfig(decoded)
	v.Extra = extra
	return nil
}

func (v ALGConfig) MarshalJSON() ([]byte, error) {
	type plain ALGConfig
	return flqdMarshalObject(plain(v), v.Extra)
}

// UPnPConfig is UCI upnpd.config. UPnP is on only when both flags are set.
type UPnPConfig struct {
	Enabled    *bool          `json:"enabled"`
	EnableUPnP *bool          `json:"enable_upnp"`
	Extra      map[string]any `json:"-"`
}

func (v *UPnPConfig) UnmarshalJSON(data []byte) error {
	type plain UPnPConfig
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, map[string]flqdFieldKind{"enabled": flqdBoolField, "enable_upnp": flqdBoolField})
	if err != nil {
		return err
	}
	*v = UPnPConfig(decoded)
	v.Extra = extra
	return nil
}

func (v UPnPConfig) MarshalJSON() ([]byte, error) {
	type plain UPnPConfig
	return flqdMarshalObject(plain(v), v.Extra)
}

func (v UPnPConfig) IsOn() bool {
	return v.Enabled != nil && *v.Enabled && v.EnableUPnP != nil && *v.EnableUPnP
}

// WiFiIsolate contains the flags returned by router_get_wifi_isolate.
type WiFiIsolate struct {
	WiFiIsolateEnable           *bool          `json:"wifi_isolate_enable"`
	MainGuestEnable             *bool          `json:"main_guest_enable"`
	LANWiFiMainEnable           *bool          `json:"lan_wifi_main_enable"`
	LANWiFiGuestEnable          *bool          `json:"lan_wifi_guest_enable"`
	WiFiMain24WiFiMain5Enable   *bool          `json:"wifimain24_wifimain5_enable"`
	WiFiGuest24WiFiGuest5Enable *bool          `json:"wifiguest24_wifiguest5_enable"`
	GuestAccessRestrictEnable   *bool          `json:"guest_access_restrict_enable"`
	Extra                       map[string]any `json:"-"`
}

func (v *WiFiIsolate) UnmarshalJSON(data []byte) error {
	type plain WiFiIsolate
	var decoded plain
	fields := map[string]flqdFieldKind{
		"wifi_isolate_enable": flqdBoolField, "main_guest_enable": flqdBoolField,
		"lan_wifi_main_enable": flqdBoolField, "lan_wifi_guest_enable": flqdBoolField,
		"wifimain24_wifimain5_enable": flqdBoolField, "wifiguest24_wifiguest5_enable": flqdBoolField,
		"guest_access_restrict_enable": flqdBoolField,
	}
	extra, err := flqdUnmarshalObject(data, &decoded, fields)
	if err != nil {
		return err
	}
	*v = WiFiIsolate(decoded)
	v.Extra = extra
	return nil
}

func (v WiFiIsolate) MarshalJSON() ([]byte, error) {
	type plain WiFiIsolate
	return flqdMarshalObject(plain(v), v.Extra)
}

// RedirectRule is a port forward or port mapping UCI firewall redirect.
type RedirectRule struct {
	Section  string         `json:"section"`
	Name     *string        `json:"name"`
	DestIP   *string        `json:"dest_ip"`
	SrcDPort *string        `json:"src_dport"`
	DestPort *string        `json:"dest_port"`
	Proto    []string       `json:"proto"`
	Target   *string        `json:"target"`
	Enabled  *bool          `json:"enabled"`
	Extra    map[string]any `json:"-"`
}

func (v *RedirectRule) UnmarshalJSON(data []byte) error {
	type plain RedirectRule
	var decoded plain
	fields := map[string]flqdFieldKind{
		"name": flqdStringField, "dest_ip": flqdStringField, "src_dport": flqdStringField,
		"dest_port": flqdStringField, "proto": flqdStringListField, "target": flqdStringField,
		"enabled": flqdBoolField,
	}
	extra, err := flqdUnmarshalObject(data, &decoded, fields)
	if err != nil {
		return err
	}
	*v = RedirectRule(decoded)
	v.Extra = extra
	if v.Proto == nil {
		v.Proto = []string{}
	}
	return nil
}

func (v RedirectRule) MarshalJSON() ([]byte, error) {
	type plain RedirectRule
	if v.Proto == nil {
		v.Proto = []string{}
	}
	return flqdMarshalObject(plain(v), v.Extra)
}

// PortFilterRule is a MAC/IP/port filter rule.
type PortFilterRule struct {
	Section  string         `json:"section"`
	Name     *string        `json:"name"`
	SrcMAC   []string       `json:"src_mac"`
	SrcIP    []string       `json:"src_ip"`
	DestIP   []string       `json:"dest_ip"`
	SrcPort  *string        `json:"src_port"`
	DestPort *string        `json:"dest_port"`
	Proto    []string       `json:"proto"`
	Target   *string        `json:"target"`
	Family   *string        `json:"family"`
	Enabled  *bool          `json:"enabled"`
	Extra    map[string]any `json:"-"`
}

func (v *PortFilterRule) UnmarshalJSON(data []byte) error {
	type plain PortFilterRule
	var decoded plain
	fields := map[string]flqdFieldKind{
		"name": flqdStringField, "src_mac": flqdStringListField, "src_ip": flqdStringListField,
		"dest_ip": flqdStringListField, "src_port": flqdStringField, "dest_port": flqdStringField,
		"proto": flqdStringListField, "target": flqdStringField, "family": flqdStringField,
		"enabled": flqdBoolField,
	}
	extra, err := flqdUnmarshalObject(data, &decoded, fields)
	if err != nil {
		return err
	}
	*v = PortFilterRule(decoded)
	v.Extra = extra
	if v.SrcMAC == nil {
		v.SrcMAC = []string{}
	}
	if v.SrcIP == nil {
		v.SrcIP = []string{}
	}
	if v.DestIP == nil {
		v.DestIP = []string{}
	}
	if v.Proto == nil {
		v.Proto = []string{}
	}
	return nil
}

func (v PortFilterRule) MarshalJSON() ([]byte, error) {
	type plain PortFilterRule
	if v.SrcMAC == nil {
		v.SrcMAC = []string{}
	}
	if v.SrcIP == nil {
		v.SrcIP = []string{}
	}
	if v.DestIP == nil {
		v.DestIP = []string{}
	}
	if v.Proto == nil {
		v.Proto = []string{}
	}
	return flqdMarshalObject(plain(v), v.Extra)
}

// DomainFilterRule is a blocked domain UCI section.
type DomainFilterRule struct {
	Section string         `json:"section"`
	FQDN    *string        `json:"fqdn"`
	Target  *string        `json:"target"`
	MAC     *string        `json:"mac"`
	Enable  *bool          `json:"enable"`
	Extra   map[string]any `json:"-"`
}

func (v *DomainFilterRule) UnmarshalJSON(data []byte) error {
	type plain DomainFilterRule
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, map[string]flqdFieldKind{
		"fqdn": flqdStringField, "target": flqdStringField, "mac": flqdStringField, "enable": flqdBoolField,
	})
	if err != nil {
		return err
	}
	*v = DomainFilterRule(decoded)
	v.Extra = extra
	return nil
}

func (v DomainFilterRule) MarshalJSON() ([]byte, error) {
	type plain DomainFilterRule
	return flqdMarshalObject(plain(v), v.Extra)
}

// IsURLFilter reports whether the URL filter page lists this rule.
func (v DomainFilterRule) IsURLFilter() bool {
	return v.Target != nil && *v.Target == "DROP" && v.FQDN != nil && *v.FQDN != "" &&
		(v.MAC == nil || *v.MAC == "")
}

type Protocol string

const (
	ProtocolTCP  Protocol = "tcp"
	ProtocolUDP  Protocol = "udp"
	ProtocolBoth Protocol = "both"
)

func (p Protocol) wire() string {
	if p == ProtocolBoth {
		return "tcp udp"
	}
	return string(p)
}

type PortForward struct {
	IPAddress string   `json:"ip_address"`
	PortStart uint16   `json:"port_start"`
	PortEnd   uint16   `json:"port_end"`
	Protocol  Protocol `json:"protocol"`
	Comment   string   `json:"comment"`
}

type PortMapping struct {
	SourcePort uint16   `json:"source_port"`
	DestIP     string   `json:"dest_ip"`
	DestPort   uint16   `json:"dest_port"`
	Protocol   Protocol `json:"protocol"`
	Comment    string   `json:"comment"`
}

type FilterProtocol string

const (
	FilterProtocolAll  FilterProtocol = "all"
	FilterProtocolTCP  FilterProtocol = "tcp"
	FilterProtocolUDP  FilterProtocol = "udp"
	FilterProtocolICMP FilterProtocol = "icmp"
)

func (p FilterProtocol) wire() string { return string(p) }

type IPFamily string

const (
	IPFamilyIPv4 IPFamily = "ipv4"
	IPFamilyIPv6 IPFamily = "ipv6"
)

type PortRange struct {
	Start uint16 `json:"start"`
	End   uint16 `json:"end"`
}

// PortFilter describes a new MAC/IP/port filter. Ports only apply to TCP/UDP.
type PortFilter struct {
	Family    IPFamily       `json:"family"`
	Protocol  FilterProtocol `json:"protocol"`
	Accept    bool           `json:"accept"`
	SrcMAC    *string        `json:"src_mac"`
	SrcIP     *string        `json:"src_ip"`
	DestIP    *string        `json:"dest_ip"`
	SrcPorts  *PortRange     `json:"src_ports"`
	DestPorts *PortRange     `json:"dest_ports"`
	Comment   string         `json:"comment"`
}

func flqdPortRange(value *PortRange) string {
	if value == nil {
		return "1-65535"
	}
	return fmt.Sprintf("%d-%d", value.Start, value.End)
}

type RouterAddPortForwardCommand struct {
	Action   string `json:"action"`
	DestIP   string `json:"dest_ip"`
	SrcDPort string `json:"src_dport"`
	Proto    string `json:"proto"`
	Comment  string `json:"comment"`
	Enabled  int    `json:"enabled"`
}

func (c *RouterAddPortForwardCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterAddPortForwardCommand) Method() string      { return "router_set_portforward" }
func (c *RouterAddPortForwardCommand) Authenticated() bool { return true }

type RouterDeletePortForwardsCommand struct {
	Action    string   `json:"action"`
	SectionID []string `json:"section_id"`
}

func (c *RouterDeletePortForwardsCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterDeletePortForwardsCommand) Method() string      { return "router_set_portforward" }
func (c *RouterDeletePortForwardsCommand) Authenticated() bool { return true }

type RouterSetPortForwardSwitchCommand struct {
	PortForwardEnable int `json:"portforward_enable"`
}

func (c *RouterSetPortForwardSwitchCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetPortForwardSwitchCommand) Method() string      { return "router_set_portforward_switch" }
func (c *RouterSetPortForwardSwitchCommand) Authenticated() bool { return true }

type RouterAddPortMappingCommand struct {
	Action   string `json:"action"`
	SrcDPort string `json:"src_dport"`
	DestPort string `json:"dest_port"`
	DestIP   string `json:"dest_ip"`
	Proto    string `json:"proto"`
	Comment  string `json:"comment"`
	Enabled  int    `json:"enabled"`
}

func (c *RouterAddPortMappingCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterAddPortMappingCommand) Method() string      { return "router_set_portmapping" }
func (c *RouterAddPortMappingCommand) Authenticated() bool { return true }

type RouterDeletePortMappingsCommand struct {
	Action    string   `json:"action"`
	SectionID []string `json:"section_id"`
}

func (c *RouterDeletePortMappingsCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterDeletePortMappingsCommand) Method() string      { return "router_set_portmapping" }
func (c *RouterDeletePortMappingsCommand) Authenticated() bool { return true }

type RouterSetPortMappingSwitchCommand struct {
	PortMappingEnable int `json:"portmapping_enable"`
}

func (c *RouterSetPortMappingSwitchCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetPortMappingSwitchCommand) Method() string      { return "router_set_portmapping_switch" }
func (c *RouterSetPortMappingSwitchCommand) Authenticated() bool { return true }

type RouterAddMACIPPortFilterCommand struct {
	Action   string  `json:"action"`
	Comment  string  `json:"comment"`
	Proto    string  `json:"proto"`
	SrcPort  *string `json:"src_port,omitempty"`
	DestPort *string `json:"dest_port,omitempty"`
	Src      string  `json:"src"`
	Dest     string  `json:"dest"`
	SrcIP    *string `json:"src_ip,omitempty"`
	DestIP   *string `json:"dest_ip,omitempty"`
	SrcMAC   *string `json:"src_mac,omitempty"`
	Target   string  `json:"target"`
	Family   string  `json:"family"`
	Enabled  int     `json:"enabled"`
}

func (c *RouterAddMACIPPortFilterCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterAddMACIPPortFilterCommand) Method() string      { return "router_set_macipport_filter" }
func (c *RouterAddMACIPPortFilterCommand) Authenticated() bool { return true }

type RouterDeleteMACIPPortFiltersCommand struct {
	Action    string   `json:"action"`
	SectionID []string `json:"section_id"`
}

func (c *RouterDeleteMACIPPortFiltersCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterDeleteMACIPPortFiltersCommand) Method() string      { return "router_set_macipport_filter" }
func (c *RouterDeleteMACIPPortFiltersCommand) Authenticated() bool { return true }

type RouterSetMACIPPortFilterSwitchCommand struct {
	MACIPPortFilterEnable int    `json:"macipport_filter_enable"`
	DefaultFirewallPolicy string `json:"default_firewall_policy"`
}

func (c *RouterSetMACIPPortFilterSwitchCommand) Module() string { return "zwrt_router.api" }
func (c *RouterSetMACIPPortFilterSwitchCommand) Method() string {
	return "router_set_macipport_filter_switch"
}
func (c *RouterSetMACIPPortFilterSwitchCommand) Authenticated() bool { return true }

type RouterAddDomainFilterCommand struct {
	Action string `json:"action"`
	Enable int    `json:"enable"`
	Target string `json:"target"`
	FQDN   string `json:"fqdn"`
}

func (c *RouterAddDomainFilterCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterAddDomainFilterCommand) Method() string      { return "router_set_domain_filter" }
func (c *RouterAddDomainFilterCommand) Authenticated() bool { return true }

type RouterDeleteDomainFiltersCommand struct {
	Action    string   `json:"action"`
	SectionID []string `json:"section_id"`
}

func (c *RouterDeleteDomainFiltersCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterDeleteDomainFiltersCommand) Method() string      { return "router_set_domain_filter" }
func (c *RouterDeleteDomainFiltersCommand) Authenticated() bool { return true }

type RouterSetNATSwitchCommand struct {
	Enable int `json:"enable"`
}

func (c *RouterSetNATSwitchCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetNATSwitchCommand) Method() string      { return "router_set_nat_switch" }
func (c *RouterSetNATSwitchCommand) Authenticated() bool { return true }

type RouterSetALGSwitchCommand struct {
	ALGSIPEnable int `json:"alg_sip_enable"`
}

func (c *RouterSetALGSwitchCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetALGSwitchCommand) Method() string      { return "router_set_alg_switch" }
func (c *RouterSetALGSwitchCommand) Authenticated() bool { return true }

type RouterSetRemoteACLCommand struct {
	IsTest                bool `json:"isTest"`
	RemoteWebAccessEnable int  `json:"remote_web_access_enable"`
	WANPingEnable         int  `json:"wan_ping_enable"`
}

func (c *RouterSetRemoteACLCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetRemoteACLCommand) Method() string      { return "router_set_remote_acl" }
func (c *RouterSetRemoteACLCommand) Authenticated() bool { return true }

type RouterGetWiFiIsolateCommand struct{}

func (c *RouterGetWiFiIsolateCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterGetWiFiIsolateCommand) Method() string      { return "router_get_wifi_isolate" }
func (c *RouterGetWiFiIsolateCommand) Authenticated() bool { return true }

type RouterSetWiFiIsolateCommand struct {
	GuestAccessRestrictEnable int `json:"guest_access_restrict_enable"`
}

func (c *RouterSetWiFiIsolateCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetWiFiIsolateCommand) Method() string      { return "router_set_wifi_isolate" }
func (c *RouterSetWiFiIsolateCommand) Authenticated() bool { return true }

func flqdZeroOne(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (c *G5tsClient) FirewallConfig(ctx context.Context) (FirewallConfig, error) {
	return flqdReadUCISection[FirewallConfig](ctx, c, "zwrt_router", "firewall")
}

func (c *G5tsClient) FirewallALGConfig(ctx context.Context) (ALGConfig, error) {
	return flqdReadUCISection[ALGConfig](ctx, c, "zwrt_router", "alg")
}

func (c *G5tsClient) FirewallUPnPConfig(ctx context.Context) (UPnPConfig, error) {
	return flqdReadUCISection[UPnPConfig](ctx, c, "upnpd", "config")
}

func (c *G5tsClient) flqdFirewallRedirects(ctx context.Context, source string) ([]RedirectRule, error) {
	sections, err := flqdReadUCISections[RedirectRule](ctx, c, "firewall", "redirect", map[string]any{"src": source})
	if err != nil {
		return nil, err
	}
	rules := make([]RedirectRule, 0, len(sections))
	for _, section := range sections {
		rule := section.Value
		rule.Section = section.Name
		if rule.Target != nil && *rule.Target != "" {
			rules = append(rules, rule)
		}
	}
	return rules, nil
}

func (c *G5tsClient) FirewallPortForwards(ctx context.Context) ([]RedirectRule, error) {
	return c.flqdFirewallRedirects(ctx, "portforward")
}

func (c *G5tsClient) FirewallPortMappings(ctx context.Context) ([]RedirectRule, error) {
	return c.flqdFirewallRedirects(ctx, "portmapping")
}

func (c *G5tsClient) FirewallPortFilters(ctx context.Context) ([]PortFilterRule, error) {
	sections, err := flqdReadUCISections[PortFilterRule](ctx, c, "firewall", "rule", map[string]any{"zte_type": "zte_macipport_filter"})
	if err != nil {
		return nil, err
	}
	rules := make([]PortFilterRule, 0, len(sections))
	for _, section := range sections {
		rule := section.Value
		rule.Section = section.Name
		if rule.Target != nil && *rule.Target != "" {
			rules = append(rules, rule)
		}
	}
	return rules, nil
}

func (c *G5tsClient) FirewallDomainFilters(ctx context.Context) ([]DomainFilterRule, error) {
	sections, err := flqdReadUCISections[DomainFilterRule](ctx, c, "zwrt_router", "domain_filter", nil)
	if err != nil {
		return nil, err
	}
	rules := make([]DomainFilterRule, 0, len(sections))
	for _, section := range sections {
		rule := section.Value
		rule.Section = section.Name
		rules = append(rules, rule)
	}
	return rules, nil
}

func (c *G5tsClient) flqdFirewallSend(ctx context.Context, command UbusCommand, action string) error {
	if _, err := c.sendCommand(ctx, command); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

func (c *G5tsClient) FirewallAddPortForward(ctx context.Context, rule *PortForward) error {
	if rule.PortStart > rule.PortEnd {
		return fmt.Errorf("port range start must not be greater than its end")
	}
	command := &RouterAddPortForwardCommand{Action: "add", DestIP: rule.IPAddress,
		SrcDPort: fmt.Sprintf("%d-%d", rule.PortStart, rule.PortEnd), Proto: rule.Protocol.wire(),
		Comment: rule.Comment, Enabled: 1}
	return c.flqdFirewallSend(ctx, command, "failed to add port forwarding rule")
}

func (c *G5tsClient) FirewallDeletePortForwards(ctx context.Context, sections []string) error {
	command := &RouterDeletePortForwardsCommand{Action: "delete", SectionID: append([]string(nil), sections...)}
	if command.SectionID == nil {
		command.SectionID = []string{}
	}
	return c.flqdFirewallSend(ctx, command, "failed to delete port forwarding rules")
}

func (c *G5tsClient) FirewallSetPortForwarding(ctx context.Context, enabled bool) error {
	return c.flqdFirewallSend(ctx, &RouterSetPortForwardSwitchCommand{PortForwardEnable: flqdZeroOne(enabled)}, "failed to switch port forwarding")
}

func (c *G5tsClient) FirewallAddPortMapping(ctx context.Context, rule *PortMapping) error {
	command := &RouterAddPortMappingCommand{Action: "add",
		SrcDPort: fmt.Sprintf("%d-%d", rule.SourcePort, rule.SourcePort),
		DestPort: fmt.Sprintf("%d-%d", rule.DestPort, rule.DestPort), DestIP: rule.DestIP,
		Proto: rule.Protocol.wire(), Comment: rule.Comment, Enabled: 1}
	return c.flqdFirewallSend(ctx, command, "failed to add port mapping rule")
}

func (c *G5tsClient) FirewallDeletePortMappings(ctx context.Context, sections []string) error {
	command := &RouterDeletePortMappingsCommand{Action: "delete", SectionID: append([]string(nil), sections...)}
	if command.SectionID == nil {
		command.SectionID = []string{}
	}
	return c.flqdFirewallSend(ctx, command, "failed to delete port mapping rules")
}

func (c *G5tsClient) FirewallSetPortMapping(ctx context.Context, enabled bool) error {
	return c.flqdFirewallSend(ctx, &RouterSetPortMappingSwitchCommand{PortMappingEnable: flqdZeroOne(enabled)}, "failed to switch port mapping")
}

func (c *G5tsClient) FirewallAddPortFilter(ctx context.Context, rule *PortFilter) error {
	ports := rule.Protocol == FilterProtocolTCP || rule.Protocol == FilterProtocolUDP
	command := &RouterAddMACIPPortFilterCommand{Action: "add", Comment: rule.Comment,
		Proto: rule.Protocol.wire(), Src: "lan", Dest: "wan", SrcIP: flqdOptionalNonEmpty(rule.SrcIP),
		DestIP: flqdOptionalNonEmpty(rule.DestIP), SrcMAC: flqdOptionalNonEmpty(rule.SrcMAC),
		Family: string(rule.Family), Enabled: 1}
	if rule.Accept {
		command.Target = "ACCEPT"
	} else {
		command.Target = "DROP"
	}
	if ports {
		command.SrcPort = flqdStringPointer(flqdPortRange(rule.SrcPorts))
		command.DestPort = flqdStringPointer(flqdPortRange(rule.DestPorts))
	}
	return c.flqdFirewallSend(ctx, command, "failed to add filter rule")
}

func (c *G5tsClient) FirewallDeletePortFilters(ctx context.Context, sections []string) error {
	command := &RouterDeleteMACIPPortFiltersCommand{Action: "delete", SectionID: append([]string(nil), sections...)}
	if command.SectionID == nil {
		command.SectionID = []string{}
	}
	return c.flqdFirewallSend(ctx, command, "failed to delete filter rules")
}

func (c *G5tsClient) FirewallSetPortFilter(ctx context.Context, enabled, defaultAccept bool) error {
	policy := "DROP"
	if defaultAccept {
		policy = "ACCEPT"
	}
	command := &RouterSetMACIPPortFilterSwitchCommand{MACIPPortFilterEnable: flqdZeroOne(enabled), DefaultFirewallPolicy: policy}
	return c.flqdFirewallSend(ctx, command, "failed to switch filter")
}

func (c *G5tsClient) FirewallAddURLFilter(ctx context.Context, domain string) error {
	command := &RouterAddDomainFilterCommand{Action: "add", Enable: 1, Target: "DROP", FQDN: domain}
	return c.flqdFirewallSend(ctx, command, "failed to add URL filter")
}

func (c *G5tsClient) FirewallDeleteDomainFilters(ctx context.Context, sections []string) error {
	command := &RouterDeleteDomainFiltersCommand{Action: "delete", SectionID: append([]string(nil), sections...)}
	if command.SectionID == nil {
		command.SectionID = []string{}
	}
	return c.flqdFirewallSend(ctx, command, "failed to delete URL filters")
}

func (c *G5tsClient) FirewallSetNAT(ctx context.Context, enabled bool) error {
	return c.flqdFirewallSend(ctx, &RouterSetNATSwitchCommand{Enable: flqdZeroOne(enabled)}, "failed to switch NAT")
}

func (c *G5tsClient) FirewallSetSIPALG(ctx context.Context, enabled bool) error {
	return c.flqdFirewallSend(ctx, &RouterSetALGSwitchCommand{ALGSIPEnable: flqdZeroOne(enabled)}, "failed to switch SIP ALG")
}

func (c *G5tsClient) FirewallSetRemoteAccess(ctx context.Context, web, ping bool) error {
	command := &RouterSetRemoteACLCommand{IsTest: false, RemoteWebAccessEnable: flqdZeroOne(web), WANPingEnable: flqdZeroOne(ping)}
	return c.flqdFirewallSend(ctx, command, "failed to set remote access")
}

func (c *G5tsClient) FirewallSetDMZ(ctx context.Context, ip *string) error {
	return c.flqdFirewallSend(ctx, &SetDmzCommand{DmzEnable: flqdZeroOne(ip != nil), DmzIP: ip}, "failed to set DMZ")
}

func (c *G5tsClient) FirewallSetUPnP(ctx context.Context, enabled bool) error {
	return c.flqdFirewallSend(ctx, &SetUpnpCommand{EnableUpnp: flqdZeroOne(enabled)}, "failed to switch UPnP")
}

func (c *G5tsClient) FirewallWiFiIsolate(ctx context.Context) (WiFiIsolate, error) {
	var result WiFiIsolate
	command := &RouterGetWiFiIsolateCommand{}
	if err := c.call(ctx, command.Module(), command.Method(), command, &result); err != nil {
		return result, fmt.Errorf("failed to get Wi-Fi isolation: %w", err)
	}
	return result, nil
}

func (c *G5tsClient) FirewallSetGuestIsolation(ctx context.Context, restrict bool) error {
	command := &RouterSetWiFiIsolateCommand{GuestAccessRestrictEnable: flqdZeroOne(restrict)}
	return c.flqdFirewallSend(ctx, command, "failed to set guest isolation")
}
