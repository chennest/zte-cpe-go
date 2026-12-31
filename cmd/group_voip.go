package cmd

import (
	"context"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newVoIPGroupCommand() *cobra.Command {
	group := newGroupCommand("voip", "VoIP voice account, servers, services and mode")

	account := groupAction("account", "Show or change SIP account", runVoIPAccount)
	account.Flags().String("display-name", "", "Display name")
	account.Flags().String("user-name", "", "User name")
	account.Flags().String("auth-user", "", "Authentication user name")
	account.Flags().String("password", "", "Authentication password")
	account.Flags().Bool("pretty", false, "Pretty-print JSON output")

	server := groupAction("server", "Show or change SIP registrar and proxies", runVoIPServer)
	server.Flags().String("registrar", "", "Registrar server")
	server.Flags().Uint32("registrar-port", 0, "Registrar port")
	server.Flags().String("proxy", "", "Proxy server")
	server.Flags().Uint32("proxy-port", 0, "Proxy port")
	server.Flags().String("outbound", "", "Outbound proxy (on or off)")
	server.Flags().String("outbound-proxy", "", "Outbound proxy server")
	server.Flags().Uint32("outbound-port", 0, "Outbound proxy port")
	server.Flags().Bool("pretty", false, "Pretty-print JSON output")

	services := groupAction("services", "Show or change call waiting, hold, three-way and forwarding", runVoIPServices)
	for _, flag := range []string{"call-waiting", "call-hold", "three-way", "forward-all", "forward-busy", "forward-no-answer"} {
		services.Flags().String(flag, "", "Switch (on or off)")
	}
	for _, flag := range []string{"forward-all-number", "forward-busy-number", "forward-no-answer-number"} {
		services.Flags().String(flag, "", "Forwarding number")
	}
	services.Flags().Bool("pretty", false, "Pretty-print JSON output")

	mode := groupAction("mode", "Show voice config or switch between VoIP and VoLTE", runVoIPMode)
	mode.Flags().String("set", "", "Voice mode (VOIP or VOLTE)")
	mode.Flags().Bool("pretty", false, "Pretty-print JSON output")

	group.AddCommand(
		groupReadAction("status", "Show SIP registration state", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.VoIPRegStatus(ctx)
		}),
		account, server, services, mode,
		groupWriteAction("voice [state]", "Developer option: enable or disable voice (needs reboot)", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				enabled, err := groupOnOffArg(args[0])
				if err != nil {
					return err
				}
				return client.SetVoiceDebug(ctx, enabled)
			}),
	)
	return group
}

func runVoIPAccount(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	display, err := groupStringFlag(cmd, "display-name")
	if err != nil {
		return err
	}
	user, err := groupStringFlag(cmd, "user-name")
	if err != nil {
		return err
	}
	authUser, err := groupStringFlag(cmd, "auth-user")
	if err != nil {
		return err
	}
	accountPassword, err := groupStringFlag(cmd, "password")
	if err != nil {
		return err
	}
	current, err := client.VoIPSIPAccount(ctx)
	if err != nil {
		return err
	}
	if groupNothingChanged(display, user, authUser, accountPassword) {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, current, pretty)
	}
	values := []string{groupString(current.DisplayName), groupString(current.UserName), groupString(current.AuthorizedUserName), groupString(current.AuthorizedPassword)}
	for i, value := range []*string{display, user, authUser, accountPassword} {
		if value != nil {
			values[i] = *value
		}
	}
	if err := client.SetVoIPSIPAccount(ctx, values[0], values[1], values[2], values[3]); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runVoIPServer(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	registrar, err := groupStringFlag(cmd, "registrar")
	if err != nil {
		return err
	}
	registrarPort, err := groupUint32Flag(cmd, "registrar-port")
	if err != nil {
		return err
	}
	proxy, err := groupStringFlag(cmd, "proxy")
	if err != nil {
		return err
	}
	proxyPort, err := groupUint32Flag(cmd, "proxy-port")
	if err != nil {
		return err
	}
	outbound, err := groupOnOffFlag(cmd, "outbound")
	if err != nil {
		return err
	}
	outboundProxy, err := groupStringFlag(cmd, "outbound-proxy")
	if err != nil {
		return err
	}
	outboundPort, err := groupUint32Flag(cmd, "outbound-port")
	if err != nil {
		return err
	}
	config, err := client.VoIPConfig(ctx)
	if err != nil {
		return err
	}
	settings := config.ServerSettings()
	if groupNothingChanged(registrar, registrarPort, proxy, proxyPort, outbound, outboundProxy, outboundPort) {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, settings, pretty)
	}
	if registrar != nil {
		settings.RegistrationServer = *registrar
	}
	if registrarPort != nil {
		settings.RegistrationServerPort = *registrarPort
	}
	if proxy != nil {
		settings.ProxyServer = *proxy
	}
	if proxyPort != nil {
		settings.ProxyServerPort = *proxyPort
	}
	if outbound != nil {
		settings.OutboundProxyEnable = *outbound
	}
	if outboundProxy != nil {
		settings.OutboundProxy = *outboundProxy
	}
	if outboundPort != nil {
		settings.OutboundProxyPort = *outboundPort
	}
	if err := client.SetVoIPServer(ctx, settings); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runVoIPServices(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	config, err := client.VoIPConfig(ctx)
	if err != nil {
		return err
	}
	settings := config.SupplementaryService()
	changed := false
	for _, item := range []struct {
		name string
		out  *bool
	}{
		{"call-waiting", &settings.CallWaiting}, {"call-hold", &settings.CallHold}, {"three-way", &settings.ThreeWayCalling},
		{"forward-all", &settings.ForwardUnconditional}, {"forward-busy", &settings.ForwardBusy}, {"forward-no-answer", &settings.ForwardNoAnswer},
	} {
		value, err := groupOnOffFlag(cmd, item.name)
		if err != nil {
			return err
		}
		if value != nil {
			*item.out = *value
			changed = true
		}
	}
	for _, item := range []struct {
		name string
		out  *string
	}{{"forward-all-number", &settings.ForwardUnconditionalNumber}, {"forward-busy-number", &settings.ForwardBusyNumber}, {"forward-no-answer-number", &settings.ForwardNoAnswerNumber}} {
		value, err := groupStringFlag(cmd, item.name)
		if err != nil {
			return err
		}
		if value != nil {
			*item.out = *value
			changed = true
		}
	}
	if !changed {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, settings, pretty)
	}
	if err := client.SetVoIPSupplementaryService(ctx, settings); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runVoIPMode(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	set, err := groupStringFlag(cmd, "set")
	if err != nil {
		return err
	}
	if set == nil {
		config, err := client.VoiceConfig(ctx)
		if err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, config, pretty)
	}
	if err := client.SetVoiceWorkType(ctx, strings.ToUpper(*set)); err != nil {
		return err
	}
	return groupOK(cmd)
}
