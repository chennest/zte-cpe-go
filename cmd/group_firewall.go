package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/1zun4/zte-cpe-go/pkg/router"
	"github.com/spf13/cobra"
)

func newFirewallGroupCommand() *cobra.Command {
	group := newGroupCommand("firewall", "Firewall, forwarding, filters, NAT, ALG, DMZ and UPnP")

	addForward := groupWriteAction("add-forward", "Add a port forwarding rule", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			ip, _ := cmd.Flags().GetString("ip")
			ports, _ := cmd.Flags().GetString("ports")
			proto, _ := cmd.Flags().GetString("proto")
			comment, _ := cmd.Flags().GetString("comment")
			if _, err := groupEnum(proto, "tcp", "udp", "both"); err != nil {
				return err
			}
			portRange, err := groupParsePortRange(ports)
			if err != nil {
				return err
			}
			return client.FirewallAddPortForward(ctx, &g5ts.PortForward{IPAddress: ip, PortStart: portRange.Start, PortEnd: portRange.End, Protocol: g5ts.Protocol(proto), Comment: comment})
		})
	addForward.Flags().String("ip", "", "LAN host")
	addForward.Flags().String("ports", "", "Port or range start-end")
	addForward.Flags().String("proto", "both", "Protocol (tcp, udp, both)")
	addForward.Flags().String("comment", "", "Comment")
	groupRequired(addForward, "ip", "ports")

	addMapping := groupWriteAction("add-mapping", "Add a port mapping rule", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			sourcePort, _ := cmd.Flags().GetUint16("src-port")
			destIP, _ := cmd.Flags().GetString("dest-ip")
			destPort, _ := cmd.Flags().GetUint16("dest-port")
			proto, _ := cmd.Flags().GetString("proto")
			comment, _ := cmd.Flags().GetString("comment")
			if _, err := groupEnum(proto, "tcp", "udp", "both"); err != nil {
				return err
			}
			return client.FirewallAddPortMapping(ctx, &g5ts.PortMapping{SourcePort: sourcePort, DestIP: destIP, DestPort: destPort, Protocol: g5ts.Protocol(proto), Comment: comment})
		})
	addMapping.Flags().Uint16("src-port", 0, "External source port")
	addMapping.Flags().String("dest-ip", "", "LAN destination IP")
	addMapping.Flags().Uint16("dest-port", 0, "LAN destination port")
	addMapping.Flags().String("proto", "both", "Protocol (tcp, udp, both)")
	addMapping.Flags().String("comment", "", "Comment")
	groupRequired(addMapping, "src-port", "dest-ip", "dest-port")

	addFilter := groupWriteAction("add-filter", "Add a MAC/IP/port filter rule", cobra.NoArgs, runFirewallAddFilter)
	addFilter.Flags().String("family", "ipv4", "IP family (ipv4 or ipv6)")
	addFilter.Flags().String("proto", "all", "Protocol (all, tcp, udp, icmp)")
	addFilter.Flags().String("action", "", "Policy (accept or drop)")
	addFilter.Flags().String("mac", "", "Source MAC")
	addFilter.Flags().String("src-ip", "", "Source IP")
	addFilter.Flags().String("dest-ip", "", "Destination IP")
	addFilter.Flags().String("src-ports", "", "Source port or start-end")
	addFilter.Flags().String("dest-ports", "", "Destination port or start-end")
	addFilter.Flags().String("comment", "", "Comment")
	groupRequired(addFilter, "action")

	setForwarding := groupWriteAction("set-forwarding [state]", "Switch port forwarding", cobra.ExactArgs(1), firewallSwitch((*g5ts.G5tsClient).FirewallSetPortForwarding))
	setMapping := groupWriteAction("set-mapping [state]", "Switch port mapping", cobra.ExactArgs(1), firewallSwitch((*g5ts.G5tsClient).FirewallSetPortMapping))
	setNAT := groupWriteAction("set-nat [state]", "Switch NAT", cobra.ExactArgs(1), firewallSwitch((*g5ts.G5tsClient).FirewallSetNAT))
	setSIP := groupWriteAction("set-sip-alg [state]", "Switch SIP ALG", cobra.ExactArgs(1), firewallSwitch((*g5ts.G5tsClient).FirewallSetSIPALG))
	setUPnP := groupWriteAction("set-upnp [state]", "Switch UPnP", cobra.ExactArgs(1), firewallSwitch((*g5ts.G5tsClient).FirewallSetUPnP))
	setUPnP.RunE = networkClientAction(setUPnP.RunE, func(ctx context.Context, client router.RouterClient, args []string) error {
		enabled, err := groupOnOffArg(args[0])
		if err != nil {
			return err
		}
		return client.SetUpnp(ctx, enabled)
	})
	setGuest := groupWriteAction("set-guest-isolation [state]", "Keep guest Wi-Fi clients away from LAN", cobra.ExactArgs(1), firewallSwitch((*g5ts.G5tsClient).FirewallSetGuestIsolation))

	setFilter := groupWriteAction("set-filter", "Switch filter and set policy for unmatched traffic", cobra.NoArgs, runFirewallSetFilter)
	setFilter.Flags().String("state", "", "Filter state (on or off)")
	setFilter.Flags().String("default-policy", "", "Default policy (accept or drop)")

	remote := groupWriteAction("set-remote-access", "Allow web UI and ping from WAN", cobra.NoArgs, runFirewallSetRemoteAccess)
	remote.Flags().String("web", "", "Web UI access (on or off)")
	remote.Flags().String("ping", "", "WAN ping (on or off)")

	dmz := groupWriteAction("set-dmz", "Set DMZ host or turn DMZ off", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			off, _ := cmd.Flags().GetBool("off")
			ip, err := groupStringFlag(cmd, "ip")
			if err != nil {
				return err
			}
			if off && ip != nil {
				return fmt.Errorf("--ip and --off cannot be used together")
			}
			if !off && ip == nil {
				return fmt.Errorf("give --ip or --off")
			}
			if off {
				return client.FirewallSetDMZ(ctx, nil)
			}
			return client.FirewallSetDMZ(ctx, ip)
		})
	dmz.Flags().String("ip", "", "DMZ host IP")
	dmz.Flags().Bool("off", false, "Disable DMZ")
	dmz.RunE = func(cmd *cobra.Command, args []string) error {
		if groupRouterType(cmd) != "mf289f" {
			return groupWithG5TS(cmd, func(ctx context.Context, client *g5ts.G5tsClient) error {
				return groupFirewallDMZ(ctx, client, cmd)
			})
		}
		return groupWithClient(cmd, func(ctx context.Context, client router.RouterClient) error {
			ip, off, err := groupFirewallDMZArgs(cmd)
			if err != nil {
				return err
			}
			if off {
				ip = nil
			}
			if err := client.SetDmz(ctx, ip); err != nil {
				return err
			}
			return groupOK(cmd)
		})
	}

	group.AddCommand(
		groupReadAction("config", "Show firewall, ALG and UPnP switches", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			firewall, err := client.FirewallConfig(ctx)
			if err != nil {
				return nil, err
			}
			alg, err := client.FirewallALGConfig(ctx)
			if err != nil {
				return nil, err
			}
			upnp, err := client.FirewallUPnPConfig(ctx)
			if err != nil {
				return nil, err
			}
			return map[string]any{"firewall": firewall, "alg": alg, "upnp": upnp}, nil
		}),
		groupReadAction("forwards", "List port forwarding rules", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.FirewallPortForwards(ctx)
		}),
		addForward,
		groupWriteAction("delete-forwards [sections...]", "Delete port forwarding rules", cobra.MinimumNArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.FirewallDeletePortForwards(ctx, args)
			}),
		setForwarding,
		groupReadAction("mappings", "List port mapping rules", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.FirewallPortMappings(ctx)
		}),
		addMapping,
		groupWriteAction("delete-mappings [sections...]", "Delete port mapping rules", cobra.MinimumNArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.FirewallDeletePortMappings(ctx, args)
			}),
		setMapping,
		groupReadAction("filters", "List MAC/IP/port filter rules", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.FirewallPortFilters(ctx)
		}),
		addFilter,
		groupWriteAction("delete-filters [sections...]", "Delete filter rules", cobra.MinimumNArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.FirewallDeletePortFilters(ctx, args)
			}),
		setFilter,
		groupAction("url-filters", "List blocked domains", runFirewallURLFilters),
		groupWriteAction("add-url-filter [domain]", "Block a domain", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.FirewallAddURLFilter(ctx, args[0])
			}),
		groupWriteAction("delete-url-filters [sections...]", "Delete blocked domains", cobra.MinimumNArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.FirewallDeleteDomainFilters(ctx, args)
			}),
		setNAT, setSIP, remote, dmz, setUPnP,
		groupReadAction("wifi-isolate", "Show Wi-Fi isolation flags", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.FirewallWiFiIsolate(ctx)
		}),
		setGuest,
	)
	urlFilters := findDirectSubcommand(group, "url-filters")
	urlFilters.Flags().Bool("all", false, "Also show per-device rules")
	urlFilters.Flags().Bool("pretty", false, "Pretty-print JSON output")
	return group
}

func firewallSwitch(method func(*g5ts.G5tsClient, context.Context, bool) error) func(context.Context, *g5ts.G5tsClient, *cobra.Command, []string) error {
	return func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
		enabled, err := groupOnOffArg(args[0])
		if err != nil {
			return err
		}
		return method(client, ctx, enabled)
	}
}

func groupParsePortRange(value string) (g5ts.PortRange, error) {
	left, right, found := strings.Cut(value, "-")
	if !found {
		right = left
	}
	start, err := strconv.ParseUint(strings.TrimSpace(left), 10, 16)
	if err != nil {
		return g5ts.PortRange{}, fmt.Errorf("invalid port in %q: %w", value, err)
	}
	end, err := strconv.ParseUint(strings.TrimSpace(right), 10, 16)
	if err != nil {
		return g5ts.PortRange{}, fmt.Errorf("invalid port in %q: %w", value, err)
	}
	if start == 0 || start > end {
		return g5ts.PortRange{}, fmt.Errorf("invalid port range %q", value)
	}
	return g5ts.PortRange{Start: uint16(start), End: uint16(end)}, nil
}

func runFirewallAddFilter(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	family, _ := cmd.Flags().GetString("family")
	proto, _ := cmd.Flags().GetString("proto")
	action, _ := cmd.Flags().GetString("action")
	if _, err := groupEnum(family, "ipv4", "ipv6"); err != nil {
		return err
	}
	if _, err := groupEnum(proto, "all", "tcp", "udp", "icmp"); err != nil {
		return err
	}
	if _, err := groupEnum(action, "accept", "drop"); err != nil {
		return err
	}
	var mac, srcIP, destIP, srcPortsArg, destPortsArg *string
	for _, item := range []struct {
		name string
		out  **string
	}{{"mac", &mac}, {"src-ip", &srcIP}, {"dest-ip", &destIP}, {"src-ports", &srcPortsArg}, {"dest-ports", &destPortsArg}} {
		value, err := groupStringFlag(cmd, item.name)
		if err != nil {
			return err
		}
		*item.out = value
	}
	if (proto == "all" || proto == "icmp") && (srcPortsArg != nil || destPortsArg != nil) {
		return fmt.Errorf("ports only apply to tcp and udp")
	}
	if mac == nil && srcIP == nil && destIP == nil && srcPortsArg == nil && destPortsArg == nil {
		return fmt.Errorf("give at least one of --mac, --src-ip, --dest-ip, --src-ports, --dest-ports")
	}
	var srcPorts, destPorts *g5ts.PortRange
	if srcPortsArg != nil {
		value, parseErr := groupParsePortRange(*srcPortsArg)
		if parseErr != nil {
			return parseErr
		}
		srcPorts = &value
	}
	if destPortsArg != nil {
		value, parseErr := groupParsePortRange(*destPortsArg)
		if parseErr != nil {
			return parseErr
		}
		destPorts = &value
	}
	comment, _ := cmd.Flags().GetString("comment")
	return client.FirewallAddPortFilter(ctx, &g5ts.PortFilter{
		Family: g5ts.IPFamily(family), Protocol: g5ts.FilterProtocol(proto), Accept: action == "accept",
		SrcMAC: mac, SrcIP: srcIP, DestIP: destIP, SrcPorts: srcPorts, DestPorts: destPorts, Comment: comment,
	})
}

func runFirewallSetFilter(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	policy, err := groupStringFlag(cmd, "default-policy")
	if err != nil {
		return err
	}
	if groupNothingChanged(state, policy) {
		return fmt.Errorf("give --state and/or --default-policy")
	}
	current, err := client.FirewallConfig(ctx)
	if err != nil {
		return err
	}
	enabled := groupBool(current.MACIPPortFilterEnable, false)
	if state != nil {
		enabled = *state
	}
	accept := current.MACIPPortFilterPolicy == nil || *current.MACIPPortFilterPolicy != "DROP"
	if policy != nil {
		value, err := groupEnum(*policy, "accept", "drop")
		if err != nil {
			return err
		}
		accept = value == "accept"
	}
	return client.FirewallSetPortFilter(ctx, enabled, accept)
}

func runFirewallSetRemoteAccess(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	web, err := groupOnOffFlag(cmd, "web")
	if err != nil {
		return err
	}
	ping, err := groupOnOffFlag(cmd, "ping")
	if err != nil {
		return err
	}
	if groupNothingChanged(web, ping) {
		return fmt.Errorf("give --web and/or --ping")
	}
	current, err := client.FirewallConfig(ctx)
	if err != nil {
		return err
	}
	return client.FirewallSetRemoteAccess(ctx,
		groupBool(current.RemoteWebAccessEnable, false) && web == nil || web != nil && *web,
		groupBool(current.WANPingEnable, false) && ping == nil || ping != nil && *ping)
}

func runFirewallURLFilters(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	rules, err := client.FirewallDomainFilters(ctx)
	if err != nil {
		return err
	}
	all, _ := cmd.Flags().GetBool("all")
	if !all {
		filtered := rules[:0]
		for _, rule := range rules {
			if rule.IsURLFilter() {
				filtered = append(filtered, rule)
			}
		}
		rules = filtered
	}
	pretty, _ := cmd.Flags().GetBool("pretty")
	return groupPrintJSON(cmd, rules, pretty)
}

func groupFirewallDMZArgs(cmd *cobra.Command) (*string, bool, error) {
	off, _ := cmd.Flags().GetBool("off")
	ip, err := groupStringFlag(cmd, "ip")
	if err != nil {
		return nil, false, err
	}
	if off && ip != nil {
		return nil, false, fmt.Errorf("--ip and --off cannot be used together")
	}
	if !off && ip == nil {
		return nil, false, fmt.Errorf("give --ip or --off")
	}
	return ip, off, nil
}

func groupFirewallDMZ(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command) error {
	ip, off, err := groupFirewallDMZArgs(cmd)
	if err != nil {
		return err
	}
	if off {
		ip = nil
	}
	if err := client.FirewallSetDMZ(ctx, ip); err != nil {
		return err
	}
	return groupOK(cmd)
}
