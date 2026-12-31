package cmd

import (
	"context"
	"fmt"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

type groupVPNOptions struct {
	autoStart, advanced                                             *bool
	server, username, secret, tunnelPassword                        *string
	level, host, remote, remoteNetwork, remoteNetmask               *string
	lifetime, keyExchange, cipherP1, hashP1, dhP1, cipherP2, hashP2 *string
}

func newVPNGroupCommand() *cobra.Command {
	group := newGroupCommand("vpn", "VPN client tunnels (PPTP, L2TP, IPsec, GRE)")

	connect := groupWriteAction("connect [vpn-type]", "Connect a tunnel (default: selected type)", cobra.MaximumNArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			typ, err := groupVPNSelectedType(ctx, client, args)
			if err != nil {
				return err
			}
			return client.VPNConnect(ctx, typ)
		})
	disconnect := groupWriteAction("disconnect [vpn-type]", "Disconnect a tunnel (default: selected type)", cobra.MaximumNArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			typ, err := groupVPNSelectedType(ctx, client, args)
			if err != nil {
				return err
			}
			return client.VPNDisconnect(ctx, typ)
		})

	set := groupWriteAction("set [vpn-type]", "Change tunnel settings; unset options keep current values", cobra.ExactArgs(1), runVPNSet)
	set.Flags().String("auto-start", "", "Connect automatically (on or off)")
	set.Flags().String("server", "", "Server address")
	set.Flags().String("username", "", "PPTP/L2TP username")
	set.Flags().String("secret", "", "PPTP/L2TP password or IPsec pre-shared key")
	set.Flags().String("tunnel-password", "", "L2TP tunnel password")
	set.Flags().String("level", "", "GRE layer 2 or 3")
	set.Flags().String("host", "", "GRE layer 3 local tunnel address")
	set.Flags().String("remote", "", "GRE layer 3 remote tunnel address")
	set.Flags().String("remote-network", "", "GRE/IPsec remote private network")
	set.Flags().String("remote-netmask", "", "GRE/IPsec remote private netmask")
	set.Flags().String("advanced", "", "IPsec advanced settings (on or off)")
	for _, flag := range []string{"lifetime", "key-exchange", "cipher-p1", "hash-p1", "dh-p1", "cipher-p2", "hash-p2"} {
		set.Flags().String(flag, "", "IPsec advanced value")
	}

	group.AddCommand(
		groupReadAction("config", "Show configuration and state of all tunnels", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.VPNConfig(ctx)
		}),
		connect, disconnect, set,
	)
	return group
}

func groupVPNSelectedType(ctx context.Context, client *g5ts.G5tsClient, args []string) (g5ts.VPNType, error) {
	if len(args) != 0 {
		typ, ok := g5ts.ParseVPNType(args[0])
		if !ok {
			return "", fmt.Errorf("invalid VPN type %q", args[0])
		}
		return typ, nil
	}
	config, err := client.VPNConfig(ctx)
	if err != nil {
		return "", err
	}
	typ, ok := config.CurrentType()
	if !ok {
		return "", fmt.Errorf("no VPN type selected; pass one")
	}
	return typ, nil
}

func runVPNSet(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	typ, ok := g5ts.ParseVPNType(args[0])
	if !ok {
		return fmt.Errorf("invalid VPN type %q", args[0])
	}
	config, err := client.VPNConfig(ctx)
	if err != nil {
		return err
	}
	settings, err := g5ts.NewVPNClientSettingsFromConfig(&config, typ)
	if err != nil {
		return err
	}
	options, err := readGroupVPNOptions(cmd)
	if err != nil {
		return err
	}
	if err := applyGroupVPNOptions(&settings, options); err != nil {
		return err
	}
	return client.SetVPNClient(ctx, settings)
}

func readGroupVPNOptions(cmd *cobra.Command) (groupVPNOptions, error) {
	var options groupVPNOptions
	var err error
	if options.autoStart, err = groupOnOffFlag(cmd, "auto-start"); err != nil {
		return options, err
	}
	if options.advanced, err = groupOnOffFlag(cmd, "advanced"); err != nil {
		return options, err
	}
	for _, item := range []struct {
		name string
		out  **string
	}{
		{"server", &options.server}, {"username", &options.username}, {"secret", &options.secret},
		{"tunnel-password", &options.tunnelPassword}, {"level", &options.level}, {"host", &options.host},
		{"remote", &options.remote}, {"remote-network", &options.remoteNetwork}, {"remote-netmask", &options.remoteNetmask},
		{"lifetime", &options.lifetime}, {"key-exchange", &options.keyExchange}, {"cipher-p1", &options.cipherP1},
		{"hash-p1", &options.hashP1}, {"dh-p1", &options.dhP1}, {"cipher-p2", &options.cipherP2}, {"hash-p2", &options.hashP2},
	} {
		value, err := groupStringFlag(cmd, item.name)
		if err != nil {
			return options, err
		}
		*item.out = value
	}
	return options, nil
}

func applyGroupVPNOptions(settings *g5ts.VPNClientSettings, a groupVPNOptions) error {
	greOnly := a.level != nil || a.host != nil || a.remote != nil
	remotePrivate := a.remoteNetwork != nil || a.remoteNetmask != nil
	reject := func(given bool, name string) error {
		if given {
			typ, _ := settings.Type()
			return fmt.Errorf("--%s does not apply to %s", name, typ)
		}
		return nil
	}
	set := func(target *string, value *string) {
		if value != nil {
			*target = *value
		}
	}
	switch typ, _ := settings.Type(); typ {
	case g5ts.VPNTypePPTP:
		s := settings.PPTP
		if err := reject(a.tunnelPassword != nil, "tunnel-password"); err != nil {
			return err
		}
		if err := reject(greOnly, "level/--host/--remote"); err != nil {
			return err
		}
		if err := reject(remotePrivate, "remote-network/--remote-netmask"); err != nil {
			return err
		}
		if a.autoStart != nil {
			s.AutoStart = *a.autoStart
		}
		set(&s.ServerAddress, a.server)
		set(&s.Username, a.username)
		set(&s.Password, a.secret)
	case g5ts.VPNTypeL2TP:
		s := settings.L2TP
		if err := reject(greOnly, "level/--host/--remote"); err != nil {
			return err
		}
		if err := reject(remotePrivate, "remote-network/--remote-netmask"); err != nil {
			return err
		}
		if a.autoStart != nil {
			s.AutoStart = *a.autoStart
		}
		set(&s.ServerAddress, a.server)
		set(&s.Username, a.username)
		set(&s.Password, a.secret)
		set(&s.TunnelPassword, a.tunnelPassword)
	case g5ts.VPNTypeGRE:
		s := settings.GRE
		if err := reject(a.username != nil || a.secret != nil, "username/--secret"); err != nil {
			return err
		}
		if err := reject(a.tunnelPassword != nil, "tunnel-password"); err != nil {
			return err
		}
		if a.autoStart != nil {
			s.AutoStart = *a.autoStart
		}
		set(&s.ServerAddress, a.server)
		set(&s.Level, a.level)
		set(&s.Host, a.host)
		set(&s.Remote, a.remote)
		set(&s.RemoteIP, a.remoteNetwork)
		set(&s.RemoteMask, a.remoteNetmask)
		if s.Level != "2" && s.Level != "3" {
			return fmt.Errorf("GRE --level must be 2 or 3")
		}
	case g5ts.VPNTypeIPsec:
		s := settings.IPsec
		if err := reject(a.username != nil, "username"); err != nil {
			return err
		}
		if err := reject(a.tunnelPassword != nil, "tunnel-password"); err != nil {
			return err
		}
		if err := reject(greOnly, "level/--host/--remote"); err != nil {
			return err
		}
		if a.autoStart != nil {
			s.AutoStart = *a.autoStart
		}
		set(&s.ServerAddress, a.server)
		set(&s.Password, a.secret)
		set(&s.RemoteAddress, a.remoteNetwork)
		set(&s.RemoteNetmask, a.remoteNetmask)
		anyAdvanced := a.lifetime != nil || a.keyExchange != nil || a.cipherP1 != nil || a.hashP1 != nil || a.dhP1 != nil || a.cipherP2 != nil || a.hashP2 != nil
		if a.advanced != nil {
			if *a.advanced {
				if s.Advanced == nil {
					s.Advanced = &g5ts.IPsecAdvanced{}
				}
			} else {
				s.Advanced = nil
			}
		} else if anyAdvanced && s.Advanced == nil {
			s.Advanced = &g5ts.IPsecAdvanced{}
		}
		if s.Advanced == nil {
			if anyAdvanced {
				return fmt.Errorf("IPsec proposal options need --advanced on")
			}
			break
		}
		set(&s.Advanced.Lifetime, a.lifetime)
		set(&s.Advanced.KeyExchange, a.keyExchange)
		set(&s.Advanced.CipherP1, a.cipherP1)
		set(&s.Advanced.HashP1, a.hashP1)
		set(&s.Advanced.DHP1, a.dhP1)
		set(&s.Advanced.CipherP2, a.cipherP2)
		set(&s.Advanced.HashP2, a.hashP2)
		return nil
	}
	if err := reject(a.advanced != nil, "advanced"); err != nil {
		return err
	}
	if err := reject(a.lifetime != nil || a.keyExchange != nil, "lifetime/--key-exchange"); err != nil {
		return err
	}
	return reject(a.cipherP1 != nil || a.hashP1 != nil || a.dhP1 != nil || a.cipherP2 != nil || a.hashP2 != nil, "cipher/hash/dh")
}
