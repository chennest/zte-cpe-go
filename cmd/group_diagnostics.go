package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newDiagnosticsGroupCommand() *cobra.Command {
	group := newGroupCommand("diagnostics", "Ping, traceroute, system log, watchdog and capture")

	ping := groupAction("ping [target]", "Ping a host from the router and print output", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
		if err := client.DiagStartPing(ctx, args[0]); err != nil {
			return err
		}
		wait, _ := cmd.Flags().GetUint64("wait")
		if err := groupSleep(ctx, time.Duration(wait)*time.Second); err != nil {
			return err
		}
		output, err := client.DiagPingLog(ctx)
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(cmd.OutOrStdout(), output)
		return err
	})
	ping.Args = cobra.ExactArgs(1)
	ping.Flags().Uint64("wait", 6, "Seconds to wait before reading output")

	traceroute := groupAction("traceroute [target]", "Run traceroute from the router and print output", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
		if err := client.DiagStartTraceroute(ctx, args[0]); err != nil {
			return err
		}
		wait, _ := cmd.Flags().GetUint64("wait")
		if err := groupSleep(ctx, time.Duration(wait)*time.Second); err != nil {
			return err
		}
		output, err := client.DiagTracerouteLog(ctx)
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(cmd.OutOrStdout(), output)
		return err
	})
	traceroute.Args = cobra.ExactArgs(1)
	traceroute.Flags().Uint64("wait", 30, "Seconds to wait before reading output")

	pingLog := groupAction("ping-log", "Print output of the last ping", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		output, err := client.DiagPingLog(ctx)
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(cmd.OutOrStdout(), output)
		return err
	})
	tracerouteLog := groupAction("traceroute-log", "Print output of the last traceroute", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		output, err := client.DiagTracerouteLog(ctx)
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(cmd.OutOrStdout(), output)
		return err
	})

	syslogLevel := groupWriteAction("set-syslog-level [level]", "Set system log level (emergency, error, warning, notice)", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			levels := map[string]string{"emergency": "1", "error": "4", "warning": "5", "notice": "6"}
			level, ok := levels[args[0]]
			if !ok {
				return fmt.Errorf("invalid syslog level %q", args[0])
			}
			return client.DiagSetSyslogLevel(ctx, level)
		})

	keyLog := groupAction("key-log", "Print key log entries", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		kindArg, _ := cmd.Flags().GetString("type")
		kind, err := groupEnum(kindArg, "all", "user", "system", "security")
		if err != nil {
			return err
		}
		output, err := client.DiagKeyLog(ctx, g5ts.KeyLogType(kind))
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(cmd.OutOrStdout(), output)
		return err
	})
	keyLog.Flags().String("type", "all", "Key log type (all, user, system, security)")

	clearKeyLog := groupWriteAction("clear-key-log", "Delete key logs", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("this deletes the key logs on the router; pass --yes to confirm")
			}
			return client.DiagClearKeyLog(ctx)
		})
	clearKeyLog.Flags().Bool("yes", false, "Confirm key log deletion")

	download := groupAction("download-key-logs", "Pack and download key logs", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		name, data, err := client.DiagDownloadKeyLogs(ctx)
		if err != nil {
			return err
		}
		output, err := groupStringFlag(cmd, "output")
		if err != nil {
			return err
		}
		path := name
		if output != nil {
			path = *output
		}
		if err := os.WriteFile(path, data, 0o666); err != nil {
			return fmt.Errorf("failed to write %s: %w", path, err)
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
		return err
	})
	download.Flags().StringP("output", "o", "", "Output file (default: router archive name)")

	afterSales := groupWriteAction("set-after-sales-log [state]", "Switch log collection for after-sales support", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			enabled, err := groupOnOffArg(args[0])
			if err != nil {
				return err
			}
			return client.DiagSetAfterSalesLog(ctx, enabled)
		})

	watchdog := groupWriteAction("set-watchdog", "Change link watchdog; unset options keep current values", cobra.NoArgs, runDiagnosticsSetWatchdog)
	watchdog.Flags().String("state", "", "Watchdog state (on or off)")
	watchdog.Flags().String("url", "", "Host to ping")
	watchdog.Flags().Uint32("ping-times", 0, "Failed pings before reboot")
	watchdog.Flags().Uint32("time-gap", 0, "Interval between checks")

	modemLog := groupWriteAction("modem-log [state]", "Start or stop modem log capture", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			running, err := groupOnOffArg(args[0])
			if err != nil {
				return err
			}
			return client.DiagSetModemLog(ctx, running)
		})

	tcpdumpStart := groupWriteAction("tcpdump-start", "Start a packet capture", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			ifaceArg, _ := cmd.Flags().GetString("interface")
			iface, err := groupEnum(ifaceArg, "lan", "wan-internet", "any")
			if err != nil {
				return err
			}
			wire := map[string]g5ts.TcpdumpInterface{"lan": g5ts.TcpdumpLAN, "wan-internet": g5ts.TcpdumpWANInternet, "any": g5ts.TcpdumpAny}[iface]
			size, _ := cmd.Flags().GetUint32("size")
			if size < 128 || size > 1500 {
				return fmt.Errorf("size must be 128-1500")
			}
			return client.DiagStartTcpdump(ctx, wire, size)
		})
	tcpdumpStart.Flags().String("interface", "any", "Capture interface (lan, wan-internet, any)")
	tcpdumpStart.Flags().Uint32("size", 128, "Capture size limit (128-1500)")

	group.AddCommand(
		ping, pingLog,
		groupWriteAction("clear-ping", "Delete ping output", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.DiagClearPing(ctx)
			}),
		traceroute, tracerouteLog,
		groupWriteAction("clear-traceroute", "Delete traceroute output", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.DiagClearTraceroute(ctx)
			}),
		groupReadAction("syslog", "Show system log level and key log settings", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.DiagSyslogConfig(ctx)
		}),
		syslogLevel, keyLog, clearKeyLog, download, afterSales,
		groupReadAction("watchdog", "Show link watchdog settings", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.DiagWatchdog(ctx)
		}),
		watchdog,
		groupReadAction("capture-status", "Show whether packet or modem log capture runs", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.DiagCaptureStatus(ctx)
		}),
		modemLog, tcpdumpStart,
		groupWriteAction("tcpdump-stop", "Stop packet capture", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.DiagStopTcpdump(ctx)
			}),
		groupAction("check-license [key]", "Check a tracing tool license key", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			result, err := client.DiagCheckLicenseKey(ctx, args[0])
			if err != nil {
				return err
			}
			return groupPrintJSON(cmd, result, true)
		}),
	)
	findDirectSubcommand(group, "check-license").Args = cobra.ExactArgs(1)
	return group
}

func runDiagnosticsSetWatchdog(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	url, err := groupStringFlag(cmd, "url")
	if err != nil {
		return err
	}
	pingTimes, err := groupUint32Flag(cmd, "ping-times")
	if err != nil {
		return err
	}
	timeGap, err := groupUint32Flag(cmd, "time-gap")
	if err != nil {
		return err
	}
	if groupNothingChanged(state, url, pingTimes, timeGap) {
		return errGroupNothingToChange
	}
	current, err := client.DiagWatchdog(ctx)
	if err != nil {
		return err
	}
	settings := g5ts.WatchdogSettings{Enabled: groupBool(current.Enable, false), URL: groupString(current.URL)}
	if current.PingTimes != nil && *current.PingTimes >= 0 && uint64(*current.PingTimes) <= uint64(^uint32(0)) {
		settings.PingTimes = uint32(*current.PingTimes)
	}
	if current.TimeGap != nil && *current.TimeGap >= 0 && uint64(*current.TimeGap) <= uint64(^uint32(0)) {
		settings.TimeGap = uint32(*current.TimeGap)
	}
	if state != nil {
		settings.Enabled = *state
	}
	if url != nil {
		settings.URL = *url
	}
	if pingTimes != nil {
		settings.PingTimes = *pingTimes
	}
	if timeGap != nil {
		settings.TimeGap = *timeGap
	}
	if settings.Enabled && (settings.URL == "" || settings.PingTimes == 0 || settings.TimeGap == 0) {
		return fmt.Errorf("--url, --ping-times and --time-gap are required when enabling")
	}
	return client.DiagSetWatchdog(ctx, settings)
}

func groupSleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
