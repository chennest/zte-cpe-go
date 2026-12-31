package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newWLANGroupCommand() *cobra.Command {
	group := newGroupCommand("wlan", "Wi-Fi SSIDs, keys, WPS, scanning, guest access and mesh")

	section := groupAction("section [name]", "Show a raw zwrt_wlan section", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
		var value any
		if err := client.WLANSection(ctx, args[0], &value); err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, value, pretty)
	})
	section.Args = cobra.ExactArgs(1)
	section.Flags().Bool("pretty", false, "Pretty-print JSON output")

	ap := groupAction("ap [section]", "Show or change an access point", runWLANAP)
	ap.Args = cobra.ExactArgs(1)
	ap.Flags().String("enabled", "", "Access point state (on or off)")
	ap.Flags().String("ssid", "", "SSID")
	ap.Flags().String("password", "", "Wi-Fi password")
	ap.Flags().String("encryption", "", "Encryption mode")
	ap.Flags().String("hidden", "", "Hidden SSID (on or off)")
	ap.Flags().String("isolate", "", "Client isolation (on or off)")
	ap.Flags().String("pmf", "", "Protected management frames (on or off)")
	ap.Flags().String("qr", "", "Show QR code in web UI (on or off)")
	ap.Flags().Bool("pretty", false, "Pretty-print JSON output")

	initial := groupWriteAction("initial-setup", "First-login Wi-Fi setup of main networks", cobra.NoArgs, runWLANInitial)
	initial.Flags().String("ssid", "", "Main SSID")
	initial.Flags().String("password", "", "Main Wi-Fi password")
	initial.Flags().String("encryption", "sae-mixed", "Encryption mode")
	initial.Flags().String("ssid-5g", "", "Separate 5 GHz SSID")
	initial.Flags().String("password-5g", "", "Separate 5 GHz password")
	groupRequired(initial, "ssid", "password")

	switchCmd := groupAction("switch", "Show or change global Wi-Fi switches", runWLANSwitch)
	switchCmd.Flags().String("wifi", "", "Wi-Fi state (on or off)")
	switchCmd.Flags().String("band-steering", "", "Band steering (on or off)")
	switchCmd.Flags().Bool("pretty", false, "Pretty-print JSON output")

	setMBB := groupWriteAction("set-mbb [fields...]", "Write raw zte_mbb fields (key=value)", cobra.MinimumNArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			fields := make(map[string]any, len(args))
			for _, field := range args {
				key, value, ok := strings.Cut(field, "=")
				if !ok {
					return fmt.Errorf("expected key=value, got %s", field)
				}
				fields[key] = value
			}
			return client.SetWLANMBBFields(ctx, fields)
		})

	radio := groupAction("radio [band]", "Show or change a chip", runWLANRadio)
	radio.Args = cobra.ExactArgs(1)
	radio.Flags().String("mode", "", "Hardware mode, e.g. 11beg or 11axa")
	radio.Flags().String("channel", "", "Channel (0 = auto)")
	radio.Flags().String("bandwidth", "", "Bandwidth, e.g. HT20 or VHT80")
	radio.Flags().String("max-clients", "", "Maximum clients")
	radio.Flags().String("wifi6", "", "Wi-Fi 6 switch (on or off)")
	radio.Flags().Bool("pretty", false, "Pretty-print JSON output")

	coverage := groupWriteAction("coverage [coverage]", "Set transmit power of both chips (long, medium, short)", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			value, err := groupEnum(args[0], "long", "medium", "short")
			if err != nil {
				return err
			}
			return client.SetWLANCoverage(ctx, g5ts.WLANCoverage(value))
		})

	guest := groupAction("guest", "Show or change guest access", runWLANGuest)
	guest.Flags().String("enabled", "", "Guest access (on or off)")
	guest.Flags().Uint32("minutes", 0, "Active time in minutes (0 = unlimited)")
	guest.Flags().Bool("pretty", false, "Pretty-print JSON output")

	macFilter := groupAction("mac-filter", "Show or change MAC filter of all access points", runWLANMACFilter)
	macFilter.Flags().String("mode", "", "Filter mode (allow, deny, disable)")
	macFilter.Flags().StringArray("add", nil, "MAC address to add")
	macFilter.Flags().StringArray("remove", nil, "MAC address to remove")
	macFilter.Flags().Bool("pretty", false, "Pretty-print JSON output")

	wpsStart := groupWriteAction("wps-start [section]", "Start WPS (push button or client PIN)", cobra.MaximumNArgs(1), runWLANWPSStart)
	wpsStart.Flags().String("pin", "", "Client PIN")
	wpsStart.Flags().String("both-bands", "", "Also start matching 5 GHz AP (on or off)")

	staConnect := groupWriteAction("sta-connect", "Connect AP bridge to upstream network", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			ssid, _ := cmd.Flags().GetString("ssid")
			psk, err := groupStringFlag(cmd, "psk")
			if err != nil {
				return err
			}
			mac, err := groupStringFlag(cmd, "mac")
			if err != nil {
				return err
			}
			encryption, err := groupStringFlag(cmd, "encryption")
			if err != nil {
				return err
			}
			return client.WLANSTAConnect(ctx, &g5ts.WLANSTAConnectCommand{SSID: &ssid, PSK: psk, MAC: mac, Encryption: encryption})
		})
	staConnect.Flags().String("ssid", "", "Upstream SSID")
	staConnect.Flags().String("psk", "", "Upstream password")
	staConnect.Flags().String("mac", "", "Upstream BSSID")
	staConnect.Flags().String("encryption", "", "Upstream encryption")
	groupRequired(staConnect, "ssid")

	nfc := groupWriteAction("nfc [state]", "Set NFC Wi-Fi tag", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			enabled, err := groupOnOffArg(args[0])
			if err != nil {
				return err
			}
			flag, _ := cmd.Flags().GetInt64("flag")
			return client.SetNFCWiFi(ctx, enabled, flag)
		})
	nfc.Flags().Int64("flag", 1, "NFC flag")

	group.AddCommand(
		groupReadAction("status", "Show Wi-Fi module state", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WLANReport(ctx)
		}),
		groupReadAction("ifaces", "List all interfaces with decrypted keys", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WLANIfaces(ctx)
		}),
		groupReadAction("keys", "Show decrypted Wi-Fi keys", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WLANKeys(ctx)
		}),
		section, ap, initial, switchCmd, setMBB, radio,
		groupWriteAction("country [code]", "Set country code of both chips", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.SetWLANCountry(ctx, args[0])
			}),
		coverage,
		groupWriteAction("beamforming [state]", "Switch beamforming", cobra.ExactArgs(1), wlanSwitch((*g5ts.G5tsClient).SetWLANBeamforming)),
		groupWriteAction("auto-channel [state]", "Switch automatic channel optimization", cobra.ExactArgs(1), wlanSwitch((*g5ts.G5tsClient).SetWLANAutoChannel)),
		groupWriteAction("optimize-channel", "Optimize channel once now", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.OptimizeWLANChannel(ctx)
			}),
		guest,
		groupReadAction("guest-left-time", "Show remaining guest access time", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WLANGuestLeftTime(ctx)
		}),
		macFilter,
		groupReadAction("wps", "Show WPS state", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WLANWPSStatus(ctx)
		}),
		wpsStart,
		groupWriteAction("scan", "Start AP bridge scan", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.WLANSTAStartScan(ctx)
			}),
		groupReadAction("scan-results", "Show AP bridge scan results", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WLANScanResults(ctx)
		}),
		staConnect,
		groupWriteAction("sta-disconnect", "Disconnect AP bridge", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.WLANSTADisconnect(ctx)
			}),
		groupReadAction("dfs", "Show DFS scan state", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WLANDFSStatus(ctx)
		}),
		groupReadAction("mesh-agents", "List connected mesh satellites", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.MeshAgents(ctx)
		}),
		groupReadAction("mesh-history", "List mesh satellites seen before", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.MeshAgentHistory(ctx)
		}),
		groupWriteAction("mesh-remove [mac]", "Forget an offline mesh satellite", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.DeleteMeshAgent(ctx, args[0])
			}),
		groupWriteAction("mesh-deploy", "Build a mesh as controller and wait for result", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.StartMeshDeploy(ctx)
			}),
		groupReadAction("wifi-move", "Import SSID and key from previous router", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.StartWiFiMoving(ctx)
		}),
		groupReadAction("wifi-move-status", "Show Wi-Fi moving state", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WiFiMovingInfo(ctx)
		}),
		nfc,
	)
	return group
}

func wlanSwitch(method func(*g5ts.G5tsClient, context.Context, bool) error) func(context.Context, *g5ts.G5tsClient, *cobra.Command, []string) error {
	return func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
		enabled, err := groupOnOffArg(args[0])
		if err != nil {
			return err
		}
		return method(client, ctx, enabled)
	}
}

func groupWLANSection(value string) (string, error) {
	return groupEnum(value, "main_2g", "main_5g", "guest_2g", "guest_5g")
}

func runWLANAP(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	name, err := groupWLANSection(args[0])
	if err != nil {
		return err
	}
	enabled, err := groupOnOffFlag(cmd, "enabled")
	if err != nil {
		return err
	}
	var ssid, password, encryption *string
	for _, item := range []struct {
		name string
		out  **string
	}{{"ssid", &ssid}, {"password", &password}, {"encryption", &encryption}} {
		value, err := groupStringFlag(cmd, item.name)
		if err != nil {
			return err
		}
		*item.out = value
	}
	hidden, err := groupOnOffFlag(cmd, "hidden")
	if err != nil {
		return err
	}
	isolate, err := groupOnOffFlag(cmd, "isolate")
	if err != nil {
		return err
	}
	pmf, err := groupOnOffFlag(cmd, "pmf")
	if err != nil {
		return err
	}
	qr, err := groupOnOffFlag(cmd, "qr")
	if err != nil {
		return err
	}
	current, err := client.WLANAP(ctx, name)
	if err != nil {
		return err
	}
	other := !groupNothingChanged(ssid, password, encryption, hidden, isolate, pmf, qr)
	if !other {
		if enabled == nil {
			pretty, _ := cmd.Flags().GetBool("pretty")
			return groupPrintJSON(cmd, current, pretty)
		}
		return client.SetWLANAPEnabled(ctx, []string{name}, *enabled)
	}
	if password == nil {
		keys, err := client.WLANKeys(ctx)
		if err != nil {
			return err
		}
		if value, ok := keys[name]; ok {
			password = &value
		}
	}
	settings := g5ts.WLANAPSettings{
		Enabled: groupBool(current.Disabled, false) == false, SSID: groupString(current.SSID),
		Hidden: groupBool(current.Hidden, false), Isolate: groupBool(current.Isolate, false),
		Encryption: groupString(current.Encryption), Password: password, PMF: groupBool(current.PMF, false),
		QRImageShow: current.QRImageShow,
	}
	if settings.Encryption == "" {
		settings.Encryption = "none"
	}
	if enabled != nil {
		settings.Enabled = *enabled
	}
	if ssid != nil {
		settings.SSID = *ssid
	}
	if encryption != nil {
		settings.Encryption = *encryption
	}
	if hidden != nil {
		settings.Hidden = *hidden
	}
	if isolate != nil {
		settings.Isolate = *isolate
	}
	if pmf != nil {
		settings.PMF = *pmf
	}
	if qr != nil {
		settings.QRImageShow = qr
	}
	if settings.SSID == "" {
		return fmt.Errorf("SSID must not be empty")
	}
	if err := client.SetWLANAPs(ctx, map[string]g5ts.WLANAPSettings{name: settings}); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runWLANInitial(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	ssid, _ := cmd.Flags().GetString("ssid")
	password, _ := cmd.Flags().GetString("password")
	encryption, _ := cmd.Flags().GetString("encryption")
	ssid5G, err := groupStringFlag(cmd, "ssid-5g")
	if err != nil {
		return err
	}
	password5G, err := groupStringFlag(cmd, "password-5g")
	if err != nil {
		return err
	}
	steering := ssid5G == nil
	settings := g5ts.WLANInitialSettings{BandSteering: steering, SSID2G: ssid, Encryption2G: encryption, Password2G: password, SyncParams: steering, SSID5G: ssid, Encryption5G: encryption, Password5G: password}
	if ssid5G != nil {
		settings.SSID5G = *ssid5G
	}
	if password5G != nil {
		settings.Password5G = *password5G
	}
	return client.SetWLANInitial(ctx, settings)
}

func runWLANSwitch(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	wifi, err := groupOnOffFlag(cmd, "wifi")
	if err != nil {
		return err
	}
	steering, err := groupOnOffFlag(cmd, "band-steering")
	if err != nil {
		return err
	}
	current, err := client.WLANMBB(ctx)
	if err != nil {
		return err
	}
	if groupNothingChanged(wifi, steering) {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, current, pretty)
	}
	enabled := groupBool(current.WiFiOnOff, true)
	if wifi != nil {
		enabled = *wifi
	}
	if steering == nil {
		steering = current.LBD
	}
	if err := client.SetWLANEnabled(ctx, enabled, steering); err != nil {
		return err
	}
	return groupOK(cmd)
}

func groupWLANRadioSettings(config g5ts.WLANRadioConfig) g5ts.WLANRadioSettings {
	channel, country, hwmode, clients := "0", "", "", "32"
	if config.Channel != nil {
		channel = *config.Channel
	}
	if config.Country != nil {
		country = *config.Country
	}
	if config.HWMode != nil {
		hwmode = *config.HWMode
	}
	if config.MaxAssoc != nil {
		clients = *config.MaxAssoc
	}
	return g5ts.WLANRadioSettings{HWMode: hwmode, Country: country, Channel: channel, MaxClients: clients, HTMode: config.HTMode}
}

func runWLANRadio(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	band, err := groupEnum(args[0], "2g", "5g")
	if err != nil {
		return err
	}
	var mode, channel, bandwidth, clients *string
	for _, item := range []struct {
		name string
		out  **string
	}{{"mode", &mode}, {"channel", &channel}, {"bandwidth", &bandwidth}, {"max-clients", &clients}} {
		value, err := groupStringFlag(cmd, item.name)
		if err != nil {
			return err
		}
		*item.out = value
	}
	wifi6, err := groupOnOffFlag(cmd, "wifi6")
	if err != nil {
		return err
	}
	report, err := client.WLANReport(ctx)
	if err != nil {
		return err
	}
	config2, err := client.WLANRadio(ctx, report.Radio2G())
	if err != nil {
		return err
	}
	config5, err := client.WLANRadio(ctx, report.Radio5G())
	if err != nil {
		return err
	}
	if groupNothingChanged(mode, channel, bandwidth, clients, wifi6) {
		pretty, _ := cmd.Flags().GetBool("pretty")
		if band == "2g" {
			return groupPrintJSON(cmd, config2, pretty)
		}
		return groupPrintJSON(cmd, config5, pretty)
	}
	settings2, settings5 := groupWLANRadioSettings(config2), groupWLANRadioSettings(config5)
	target := &settings2
	if band == "5g" {
		target = &settings5
	}
	if mode != nil {
		target.HWMode = *mode
	}
	if channel != nil {
		target.Channel = *channel
	}
	if bandwidth != nil {
		target.HTMode = bandwidth
	}
	if clients != nil {
		target.MaxClients = *clients
	}
	if wifi6 == nil {
		mbb, err := client.WLANMBB(ctx)
		if err != nil {
			return err
		}
		wifi6 = groupBoolPointer(groupBool(mbb.WiFi6Switch, true))
	}
	if err := client.SetWLANRadios(ctx, settings2, settings5, *wifi6); err != nil {
		return err
	}
	return groupOK(cmd)
}

func groupBoolPointer(value bool) *bool { return &value }

func runWLANGuest(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	enabled, err := groupOnOffFlag(cmd, "enabled")
	if err != nil {
		return err
	}
	minutes, err := groupUint32Flag(cmd, "minutes")
	if err != nil {
		return err
	}
	current, err := client.WLANAP(ctx, "guest_2g")
	if err != nil {
		return err
	}
	if groupNothingChanged(enabled, minutes) {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, current, pretty)
	}
	guestEnabled := current.Disabled != nil && !*current.Disabled
	if enabled != nil {
		guestEnabled = *enabled
	}
	guestMinutes := uint32(0)
	if current.GuestActiveTime != nil && *current.GuestActiveTime > 0 && uint64(*current.GuestActiveTime) <= uint64(^uint32(0)) {
		guestMinutes = uint32(*current.GuestActiveTime)
	}
	if minutes != nil {
		guestMinutes = *minutes
	}
	if err := client.SetWLANGuest(ctx, guestEnabled, guestMinutes); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runWLANMACFilter(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	modeArg, err := groupStringFlag(cmd, "mode")
	if err != nil {
		return err
	}
	add, err := cmd.Flags().GetStringArray("add")
	if err != nil {
		return err
	}
	remove, err := cmd.Flags().GetStringArray("remove")
	if err != nil {
		return err
	}
	current, err := client.WLANAP(ctx, "main_2g")
	if err != nil {
		return err
	}
	if modeArg == nil && len(add) == 0 && len(remove) == 0 {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, current, pretty)
	}
	mode := g5ts.WLANMACFilterDisable
	if current.MACFilter != nil {
		if parsed, ok := g5ts.ParseWLANMACFilterMode(*current.MACFilter); ok {
			mode = parsed
		}
	}
	if modeArg != nil {
		value, err := groupEnum(*modeArg, "allow", "deny", "disable")
		if err != nil {
			return err
		}
		mode = g5ts.WLANMACFilterMode(value)
	}
	if len(add) == 0 && len(remove) == 0 {
		if err := client.SetWLANMACFilterMode(ctx, mode); err != nil {
			return err
		}
		return groupOK(cmd)
	}
	if mode == g5ts.WLANMACFilterDisable {
		return fmt.Errorf("choose --mode allow or deny to edit the MAC list")
	}
	list := append([]string(nil), current.ACLList...)
	list = slicesDeleteFold(list, remove)
	for _, mac := range add {
		if !slicesContainsFold(list, mac) {
			list = append(list, mac)
		}
	}
	if err := client.SetWLANMACFilter(ctx, mode, list); err != nil {
		return err
	}
	return groupOK(cmd)
}

func slicesDeleteFold(values, remove []string) []string {
	result := values[:0]
	for _, value := range values {
		if !slicesContainsFold(remove, value) {
			result = append(result, value)
		}
	}
	return result
}

func slicesContainsFold(values []string, wanted string) bool {
	for _, value := range values {
		if strings.EqualFold(value, wanted) {
			return true
		}
	}
	return false
}

func runWLANWPSStart(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	section := "main_2g"
	if len(args) != 0 {
		var err error
		section, err = groupWLANSection(args[0])
		if err != nil {
			return err
		}
	}
	pin, err := groupStringFlag(cmd, "pin")
	if err != nil {
		return err
	}
	both, err := groupOnOffFlag(cmd, "both-bands")
	if err != nil {
		return err
	}
	if both == nil {
		value := false
		if section == "main_2g" || section == "guest_2g" {
			mbb, err := client.WLANMBB(ctx)
			if err != nil {
				return err
			}
			value = groupBool(mbb.LBD, false)
		}
		both = &value
	}
	action := g5ts.WPSPushButton()
	if pin != nil {
		action = g5ts.WPSStationPIN(*pin)
	}
	return client.StartWPS(ctx, section, action, *both)
}
