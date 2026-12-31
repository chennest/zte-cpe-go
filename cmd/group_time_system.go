package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newTimeGroupCommand() *cobra.Command {
	group := newGroupCommand("time", "System time and SNTP")

	auto := groupWriteAction("set-auto", "Use SNTP time; unspecified options keep current values", cobra.NoArgs, runTimeSetAuto)
	auto.Flags().String("timezone", "", "Time zone index, e.g. 1-1")
	auto.Flags().String("dst", "", "DST state (on or off)")
	auto.Flags().String("dst-start", "", "DST start, e.g. 5_0_3_02_00_00")
	auto.Flags().String("dst-end", "", "DST end")
	auto.Flags().String("dst-bias", "", "DST bias, hh_mm_ss")
	auto.Flags().StringSlice("server", nil, "Up to three NTP servers (replaces current list)")

	group.AddCommand(
		groupReadAction("now", "Show current local time", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SystemTime(ctx)
		}),
		groupReadAction("mode", "Show time source", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SystemTimeMode(ctx)
		}),
		groupReadAction("sync-state", "Show whether SNTP has synchronized", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SNTPSyncState(ctx)
		}),
		groupReadAction("settings", "Show SNTP settings", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SNTPSettings(ctx)
		}),
		groupReadAction("status", "Show time status", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SNTPStatus(ctx)
		}),
		groupAction("dst [timezone]", "Show default DST rule of a time zone index", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			rule, err := client.DSTRule(ctx, args[0])
			if err != nil {
				return err
			}
			pretty, _ := cmd.Flags().GetBool("pretty")
			return groupPrintJSON(cmd, rule, pretty)
		}),
		auto,
		groupWriteAction("set-manual [time]", "Set clock manually (YYYY-MM-DD HH:MM[:SS])", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04"} {
					value, err := time.Parse(layout, args[0])
					if err == nil {
						return client.SetManualTime(ctx, value)
					}
				}
				return fmt.Errorf("invalid time %q, expected YYYY-MM-DD HH:MM[:SS]", args[0])
			}),
	)
	dst := findDirectSubcommand(group, "dst")
	dst.Args = cobra.ExactArgs(1)
	dst.Flags().Bool("pretty", false, "Pretty-print JSON output")
	return group
}

func runTimeSetAuto(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	timezone, err := groupStringFlag(cmd, "timezone")
	if err != nil {
		return err
	}
	dst, err := groupOnOffFlag(cmd, "dst")
	if err != nil {
		return err
	}
	dstStart, err := groupStringFlag(cmd, "dst-start")
	if err != nil {
		return err
	}
	dstEnd, err := groupStringFlag(cmd, "dst-end")
	if err != nil {
		return err
	}
	dstBias, err := groupStringFlag(cmd, "dst-bias")
	if err != nil {
		return err
	}
	var servers []string
	serversChanged := cmd.Flags().Changed("server")
	if serversChanged {
		servers, err = cmd.Flags().GetStringSlice("server")
		if err != nil {
			return err
		}
		if len(servers) < 1 || len(servers) > 3 {
			return fmt.Errorf("--server accepts one to three servers")
		}
	}
	current, err := client.SNTPSettings(ctx)
	if err != nil {
		return err
	}
	settings := g5ts.NewAutoTimeSettings(current)
	if timezone != nil && *timezone != settings.Timezone {
		rule, err := client.DSTRule(ctx, *timezone)
		if err != nil {
			return err
		}
		settings.DSTStart = groupString(rule.DSTStart)
		settings.DSTEnd = groupString(rule.DSTEnd)
		settings.DSTBias = groupString(rule.DSTBias)
		if settings.DSTStart == "" {
			settings.DSTEnable = false
		}
		settings.Timezone = *timezone
	}
	if dst != nil {
		settings.DSTEnable = *dst
	}
	if dstStart != nil {
		settings.DSTStart = *dstStart
	}
	if dstEnd != nil {
		settings.DSTEnd = *dstEnd
	}
	if dstBias != nil {
		settings.DSTBias = *dstBias
	}
	if serversChanged {
		settings.Servers = [3]string{}
		copy(settings.Servers[:], servers)
	}
	if settings.Servers[0] == "" && settings.Servers[1] == "" && settings.Servers[2] == "" {
		return fmt.Errorf("at least one NTP server is required")
	}
	return client.SetAutoTime(ctx, settings)
}

func newSystemGroupCommand() *cobra.Command {
	group := newGroupCommand("system", "TR-069, sleep, thermal, NFC, apps and telemetry")

	tr069 := groupAction("tr069", "Show or change TR-069 (CWMP) settings", runSystemTR069)
	tr069.Flags().String("enable", "", "CWMP state (on or off)")
	tr069.Flags().String("url", "", "ACS URL")
	tr069.Flags().String("username", "", "ACS username")
	tr069.Flags().String("password", "", "ACS password")
	tr069.Flags().String("request-username", "", "Connection request username")
	tr069.Flags().String("request-password", "", "Connection request password")
	tr069.Flags().Uint32("request-port", 0, "Connection request port")
	tr069.Flags().String("periodic-inform", "", "Periodic inform (on or off)")
	tr069.Flags().Uint64("interval", 0, "Periodic inform interval in seconds")
	tr069.Flags().Bool("pretty", false, "Pretty-print JSON output")

	sleep := groupAction("sleep", "Show or change Wi-Fi sleep schedule", runSystemSleep)
	sleep.Flags().String("enable", "", "Sleep schedule (on or off)")
	sleep.Flags().String("wakeup", "", "Wake-up time (HH:MM)")
	sleep.Flags().String("sleep", "", "Sleep time (HH:MM)")
	sleep.Flags().Bool("pretty", false, "Pretty-print JSON output")

	thermal := groupAction("thermal [state]", "Show or change thermal control", runSystemThermal)
	thermal.Args = cobra.MaximumNArgs(1)
	thermal.Flags().Bool("pretty", false, "Pretty-print JSON output")

	appInstall := groupWriteAction("app-install", "Install an app package already uploaded to router", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("installing an app changes the router firmware; pass --yes to confirm")
			}
			file, _ := cmd.Flags().GetString("file")
			return client.InstallApp(ctx, file)
		})
	appInstall.Flags().String("file", "plugin.ipk", "Package filename")
	appInstall.Flags().Bool("yes", false, "Confirm app installation")

	appRemove := groupWriteAction("app-remove [file]", "Remove an installed app", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("pass --yes to confirm removing %s", args[0])
			}
			return client.RemoveApp(ctx, args[0])
		})
	appRemove.Flags().Bool("yes", false, "Confirm app removal")

	sales := groupWriteAction("sales-register [state]", "Turn sales registration on or off", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			enabled, err := groupOnOffArg(args[0])
			if err != nil {
				return err
			}
			return client.SetSalesRegister(ctx, enabled)
		})

	userImprov := groupAction("user-improv [state]", "Show or change usage statistics program", runSystemUserImprov)
	userImprov.Args = cobra.MaximumNArgs(1)
	userImprov.Flags().Bool("pretty", false, "Pretty-print JSON output")

	group.AddCommand(
		tr069, sleep, thermal,
		groupReadAction("nfc", "Show NFC settings", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.NFCInfo(ctx)
		}),
		groupReadAction("apps", "List installed apps", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.InstalledApps(ctx)
		}),
		appInstall, appRemove, sales, userImprov,
	)
	return group
}

func runSystemTR069(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	enable, err := groupOnOffFlag(cmd, "enable")
	if err != nil {
		return err
	}
	periodic, err := groupOnOffFlag(cmd, "periodic-inform")
	if err != nil {
		return err
	}
	port, err := groupUint32Flag(cmd, "request-port")
	if err != nil {
		return err
	}
	interval, err := groupUint64Flag(cmd, "interval")
	if err != nil {
		return err
	}
	var url, username, serverPassword, requestUser, requestPassword *string
	for _, item := range []struct {
		name string
		out  **string
	}{{"url", &url}, {"username", &username}, {"password", &serverPassword}, {"request-username", &requestUser}, {"request-password", &requestPassword}} {
		value, err := groupStringFlag(cmd, item.name)
		if err != nil {
			return err
		}
		*item.out = value
	}
	current, err := client.TR069ACSInfo(ctx)
	if err != nil {
		return err
	}
	if groupNothingChanged(enable, periodic, port, interval, url, username, serverPassword, requestUser, requestPassword) {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, current, pretty)
	}
	settings := current.Settings()
	if enable != nil {
		settings.EnableCWMP = *enable
	}
	if url != nil {
		settings.ServerURL = *url
	}
	if username != nil {
		settings.ServerUsername = *username
	}
	if serverPassword != nil {
		settings.ServerPassword = *serverPassword
	}
	if requestUser != nil {
		settings.ConnectionRequestUsername = *requestUser
	}
	if requestPassword != nil {
		settings.ConnectionRequestPassword = *requestPassword
	}
	if port != nil {
		settings.ConnectionRequestPort = *port
	}
	if periodic != nil {
		settings.PeriodicInformEnable = *periodic
	}
	if interval != nil {
		settings.PeriodicInformInterval = *interval
	}
	if err := client.SetTR069ACS(ctx, settings); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runSystemSleep(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	enable, err := groupOnOffFlag(cmd, "enable")
	if err != nil {
		return err
	}
	wakeupArg, err := groupStringFlag(cmd, "wakeup")
	if err != nil {
		return err
	}
	sleepArg, err := groupStringFlag(cmd, "sleep")
	if err != nil {
		return err
	}
	current, err := client.SleepParameters(ctx)
	if err != nil {
		return err
	}
	if groupNothingChanged(enable, wakeupArg, sleepArg) {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, current, pretty)
	}
	enabled := current.Enabled()
	if enable != nil {
		enabled = *enable
	}
	if !enabled {
		if err := client.SetSleepParameters(ctx, nil); err != nil {
			return err
		}
		return groupOK(cmd)
	}
	wakeup, sleep := "06:00", "22:00"
	if current.Time.Wakeup != nil && *current.Time.Wakeup != "" {
		wakeup = *current.Time.Wakeup
	}
	if current.Time.Sleep != nil && *current.Time.Sleep != "" {
		sleep = *current.Time.Sleep
	}
	if wakeupArg != nil {
		wakeup = *wakeupArg
	}
	if sleepArg != nil {
		sleep = *sleepArg
	}
	wakeup, err = g5ts.NormalizeHHMM(wakeup)
	if err != nil {
		return err
	}
	sleep, err = g5ts.NormalizeHHMM(sleep)
	if err != nil {
		return err
	}
	if err := client.SetSleepParameters(ctx, &g5ts.SleepSchedule{Wakeup: wakeup, Sleep: sleep}); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runSystemThermal(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		policy, err := client.ThermalPolicy(ctx)
		if err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, policy, pretty)
	}
	enabled, err := groupOnOffArg(args[0])
	if err != nil {
		return err
	}
	if err := client.SetThermalControl(ctx, enabled); err != nil {
		return err
	}
	return groupOK(cmd)
}

func runSystemUserImprov(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		settings, err := client.TR069Switch(ctx)
		if err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, settings, pretty)
	}
	enabled, err := groupOnOffArg(args[0])
	if err != nil {
		return err
	}
	if err := client.SetUserImprov(ctx, enabled); err != nil {
		return err
	}
	return groupOK(cmd)
}
