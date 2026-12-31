package cmd

import (
	"context"
	"fmt"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/1zun4/zte-cpe-go/pkg/router"
	"github.com/spf13/cobra"
)

func newLANGroupCommand() *cobra.Command {
	group := newGroupCommand("lan", "LAN, DHCP, WAN mode, devices, hostnames and MAC/IP binding")

	status := groupAction("status", "Show router status (WAN mode, cable WAN state)", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		noAuth, _ := cmd.Flags().GetBool("no-auth")
		var value g5ts.RouterStatus
		var err error
		if noAuth {
			value, err = client.LANRouterStatusNoAuth(ctx)
		} else {
			value, err = client.LANRouterStatus(ctx)
		}
		if err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, value, pretty)
	})
	status.Flags().Bool("no-auth", false, "Use the call that works without logging in")
	status.Flags().Bool("pretty", false, "Pretty-print JSON output")

	devices := groupAction("devices", "List devices", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		kind, _ := cmd.Flags().GetString("kind")
		if _, err := groupEnum(kind, "all", "cable", "wireless", "offline"); err != nil {
			return err
		}
		var value any
		var err error
		switch kind {
		case "cable":
			value, err = client.LANCableDevices(ctx)
		case "wireless":
			value, err = client.LANWirelessDevices(ctx)
		case "offline":
			value, err = client.LANOfflineDevices(ctx)
		default:
			var cable, wireless, offline []g5ts.AccessDevice
			if cable, err = client.LANCableDevices(ctx); err != nil {
				return err
			}
			if wireless, err = client.LANWirelessDevices(ctx); err != nil {
				return err
			}
			if offline, err = client.LANOfflineDevices(ctx); err != nil {
				return err
			}
			value = map[string]any{"cable": cable, "wireless": wireless, "offline": offline}
		}
		if err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, value, pretty)
	})
	devices.Flags().String("kind", "all", "Device kind (all, cable, wireless, offline)")
	devices.Flags().Bool("pretty", false, "Pretty-print JSON output")

	settings := groupAction("settings", "Show or change LAN address and DHCP server", runLANSettings)
	settings.Flags().String("ip", "", "Router IP address")
	settings.Flags().String("netmask", "", "Subnet mask")
	settings.Flags().String("dhcp", "", "DHCP server (on or off)")
	settings.Flags().String("dhcp-start", "", "First DHCP address")
	settings.Flags().String("dhcp-end", "", "Last DHCP address")
	settings.Flags().Uint32("lease-hours", 0, "DHCP lease hours")

	mtu := groupAction("mtu", "Show or change MTU and MSS", runLANMTU)
	mtu.Flags().Uint32("mtu", 0, "MTU value")
	mtu.Flags().Uint32("mss", 0, "MSS value")

	wanSource := groupWriteAction("set-wan-source [source]", "Select WAN source (mobile, bridge, auto, cable)", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			source, err := groupEnum(args[0], "mobile", "bridge", "auto", "cable")
			if err != nil {
				return err
			}
			return client.LANSetWANSource(ctx, g5ts.WANSource(source))
		})

	cable := groupWriteAction("set-cable [mode]", "Configure cable WAN (dhcp, static, pppoe)", cobra.ExactArgs(1), runLANSetCable)
	cable.Flags().String("ip", "", "Static IP address")
	cable.Flags().String("netmask", "", "Static subnet mask")
	cable.Flags().String("gateway", "", "Static gateway")
	cable.Flags().String("dns1", "", "Primary DNS server")
	cable.Flags().String("dns2", "", "Secondary DNS server")
	cable.Flags().String("username", "", "PPPoE username")
	cable.Flags().String("password", "", "PPPoE password")

	leases := groupReadAction("leases", "Show MAC/IP binding and DHCP static leases", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
		binding, err := client.LANMACIPBindingEnabled(ctx)
		if err != nil {
			return nil, err
		}
		leases, err := client.LANStaticLeases(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"mac_ip_binding": binding, "leases": leases}, nil
	})

	macBinding := groupWriteAction("set-mac-ip-binding [state]", "Only let devices with static leases use LAN", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			enabled, err := groupOnOffArg(args[0])
			if err != nil {
				return err
			}
			return client.LANSetMACIPBinding(ctx, enabled)
		})

	uci := groupAction("uci [section]", "Show a raw UCI section (router-dhcp, router-network, network-lan, dhcp-lan)", runLANUCI)
	uci.Args = cobra.ExactArgs(1)
	uci.Flags().Bool("pretty", false, "Pretty-print JSON output")

	setDNS := &cobra.Command{Use: "set-dns [servers...]", Short: "Set DNS servers, or auto", Args: cobra.RangeArgs(1, 2)}
	setDNS.RunE = func(cmd *cobra.Command, args []string) error {
		var manual *[2]string
		if len(args) == 1 {
			if args[0] != "auto" {
				return fmt.Errorf("give auto or two DNS servers")
			}
		} else {
			manual = &[2]string{args[0], args[1]}
		}
		return groupWithClient(cmd, func(ctx context.Context, client router.RouterClient) error {
			if err := client.SetDNS(ctx, manual); err != nil {
				return err
			}
			return groupOK(cmd)
		})
	}

	group.AddCommand(
		status,
		groupReadAction("counts", "Show number of connected and offline devices", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.LANUserCount(ctx)
		}),
		devices,
		groupWriteAction("forget-offline [mac]", "Forget an offline device", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.LANDeleteOfflineDevice(ctx, args[0])
			}),
		groupReadAction("arp", "Show the ARP table", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.LANARPTable(ctx)
		}),
		groupReadAction("hostnames", "List hostnames renamed by the user", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.LANHostnameOverrides(ctx)
		}),
		groupWriteAction("set-hostname [mac] [hostname]", "Rename a device", cobra.ExactArgs(2),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.LANSetHostname(ctx, args[0], args[1])
			}),
		settings, mtu,
		groupReadAction("wan", "Show WAN mode parameters (passwords decrypted)", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.LANWANModePara(ctx)
		}),
		wanSource, cable,
		groupReadAction("pppoe-move", "Read PPPoE credentials from old router on WAN (up to 90s)", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.LANPPPoEMove(ctx)
		}),
		leases,
		groupWriteAction("add-lease [mac] [ip]", "Add a DHCP static lease", cobra.ExactArgs(2),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.LANAddStaticLease(ctx, args[0], args[1])
			}),
		groupWriteAction("delete-leases [sections...]", "Delete DHCP static leases by section name", cobra.MinimumNArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.LANDeleteStaticLeases(ctx, args)
			}),
		macBinding, setDNS, uci,
	)
	// Rust always pretty-prints successful PPPoE credential discovery.
	findDirectSubcommand(group, "pppoe-move").RunE = func(cmd *cobra.Command, args []string) error {
		return groupWithG5TS(cmd, func(ctx context.Context, client *g5ts.G5tsClient) error {
			value, err := client.LANPPPoEMove(ctx)
			if err != nil {
				return err
			}
			return groupPrintJSON(cmd, value, true)
		})
	}
	return group
}

func runLANSettings(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	ip, err := groupStringFlag(cmd, "ip")
	if err != nil {
		return err
	}
	netmask, err := groupStringFlag(cmd, "netmask")
	if err != nil {
		return err
	}
	dhcp, err := groupOnOffFlag(cmd, "dhcp")
	if err != nil {
		return err
	}
	start, err := groupStringFlag(cmd, "dhcp-start")
	if err != nil {
		return err
	}
	end, err := groupStringFlag(cmd, "dhcp-end")
	if err != nil {
		return err
	}
	lease, err := groupUint32Flag(cmd, "lease-hours")
	if err != nil {
		return err
	}
	current, err := client.LANSettings(ctx)
	if err != nil {
		return err
	}
	if groupNothingChanged(ip, netmask, dhcp, start, end, lease) {
		return groupPrintJSON(cmd, current, true)
	}
	if ip != nil {
		current.IPAddress = *ip
	}
	if netmask != nil {
		current.SubnetMask = *netmask
	}
	if dhcp != nil {
		current.DHCPEnabled = *dhcp
	}
	if start != nil {
		current.DHCPStart = *start
	}
	if end != nil {
		current.DHCPEnd = *end
	}
	if lease != nil {
		current.LeaseHours = *lease
	}
	if current.LeaseHours == 0 {
		return fmt.Errorf("lease time must be at least one hour")
	}
	return client.LANSetSettings(ctx, &current)
}

func runLANMTU(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	mtu, err := groupUint32Flag(cmd, "mtu")
	if err != nil {
		return err
	}
	mss, err := groupUint32Flag(cmd, "mss")
	if err != nil {
		return err
	}
	current, err := client.LANWANMTU(ctx)
	if err != nil {
		return err
	}
	if groupNothingChanged(mtu, mss) {
		return groupPrintJSON(cmd, current, true)
	}
	if mtu != nil {
		current.MTU = *mtu
	}
	if mss != nil {
		current.MSS = *mss
	}
	if err := client.LANSetWANMTU(ctx, current); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runLANSetCable(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	mode, err := groupEnum(args[0], "dhcp", "static", "pppoe")
	if err != nil {
		return err
	}
	if mode == "dhcp" {
		return client.LANSetCableDHCP(ctx)
	}
	var ip, netmask, gateway, dns1, dns2, username, cablePassword *string
	for _, item := range []struct {
		name   string
		target **string
	}{
		{"ip", &ip}, {"netmask", &netmask}, {"gateway", &gateway},
		{"dns1", &dns1}, {"dns2", &dns2}, {"username", &username}, {"password", &cablePassword},
	} {
		value, err := groupStringFlag(cmd, item.name)
		if err != nil {
			return err
		}
		*item.target = value
	}
	current, err := client.LANWANModePara(ctx)
	if err != nil {
		return err
	}
	if mode == "static" {
		settings := current.StaticWANModeInfo
		if ip != nil {
			settings.IPAddr = ip
		}
		if netmask != nil {
			settings.Netmask = netmask
		}
		if gateway != nil {
			settings.Gateway = gateway
		}
		if dns1 != nil {
			settings.PreDNS = dns1
		}
		if dns2 != nil {
			settings.StbDNS = dns2
		}
		for _, value := range []*string{settings.IPAddr, settings.Netmask, settings.Gateway} {
			if value == nil || *value == "" || *value == "0.0.0.0" {
				return fmt.Errorf("--ip, --netmask and --gateway are required for static mode")
			}
		}
		return client.LANSetCableStatic(ctx, &settings)
	}
	credentials := g5ts.PPPoECredentials{Username: groupString(current.PPPoEWANModeInfo.Username), Password: groupString(current.PPPoEWANModeInfo.Password)}
	if username != nil {
		credentials.Username = *username
	}
	if cablePassword != nil {
		credentials.Password = *cablePassword
	}
	if credentials.Username == "" {
		return fmt.Errorf("--username is required for PPPoE")
	}
	return client.LANSetCablePPPoE(ctx, &credentials)
}

func runLANUCI(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	section, err := groupEnum(args[0], "router-dhcp", "router-network", "network-lan", "dhcp-lan")
	if err != nil {
		return err
	}
	var value any
	switch section {
	case "router-dhcp":
		value, err = client.LANUCIRouterDHCP(ctx)
	case "router-network":
		value, err = client.LANUCIRouterNetwork(ctx)
	case "network-lan":
		value, err = client.LANUCINetworkLAN(ctx)
	case "dhcp-lan":
		value, err = client.LANUCIDHCPLAN(ctx)
	}
	if err != nil {
		return err
	}
	pretty, _ := cmd.Flags().GetBool("pretty")
	return groupPrintJSON(cmd, value, pretty)
}
