package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/1zun4/zte-cpe-go/pkg/router"
	"github.com/spf13/cobra"
)

func newDataGroupCommand() *cobra.Command {
	group := newGroupCommand("data", "Data usage statistics, monthly limit and WAN interface")

	stats := groupAction("stats", "Show mobile data usage of the current month", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		statsType, err := cmd.Flags().GetInt32("type")
		if err != nil {
			return err
		}
		value, err := client.TrafficStatsOfType(ctx, statsType)
		if err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, value, pretty)
	})
	stats.Flags().Int32("type", 2, "Statistics type (the web UI uses 2 = month)")
	stats.Flags().Bool("pretty", false, "Pretty-print JSON output")

	setIface := groupWriteAction("set-iface", "Change connection settings", cobra.NoArgs, runDataSetIface)
	setIface.Flags().String("connect", "", "Connect (on) or disconnect (off)")
	setIface.Flags().String("auto-connect", "", "Connect automatically (on or off)")
	setIface.Flags().String("roaming", "", "Allow data while roaming (on or off)")
	setIface.RunE = func(cmd *cobra.Command, args []string) error {
		if groupRouterType(cmd) == "mf289f" {
			return groupWithClient(cmd, func(ctx context.Context, client router.RouterClient) error {
				if err := runDataSetIFaceMF(ctx, client, cmd); err != nil {
					return err
				}
				return groupOK(cmd)
			})
		}
		return groupWithG5TS(cmd, func(ctx context.Context, client *g5ts.G5tsClient) error {
			if err := runDataSetIface(ctx, client, cmd, args); err != nil {
				return err
			}
			return groupOK(cmd)
		})
	}

	setLimit := groupWriteAction("set-limit", "Change the monthly limit", cobra.NoArgs, runDataSetLimit)
	setLimit.Flags().String("state", "", "Monthly limit state (on or off)")
	setLimit.Flags().String("type", "", "Limit type (time or data)")
	setLimit.Flags().Uint64("value", 0, "Seconds for a time limit, data volume for a data limit")
	setLimit.Flags().Int64("alert", 0, "Alert threshold in percent")

	setClearDay := groupWriteAction("set-clear-day", "Change the automatic monthly reset", cobra.NoArgs, runDataSetClearDay)
	setClearDay.Flags().String("state", "", "Automatic reset state (on or off)")
	setClearDay.Flags().Uint8("day", 0, "Day of month (1-31)")

	calibrate := groupWriteAction("calibrate [value]", "Correct the counter of the current month", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			kindArg, _ := cmd.Flags().GetString("type")
			kind, err := groupTrafficLimitType(kindArg)
			if err != nil {
				return err
			}
			value, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid calibration value %q: %w", args[0], err)
			}
			return client.CalibrateTraffic(ctx, kind, value)
		})
	calibrate.Flags().String("type", "", "Counter type (time or data)")
	groupRequired(calibrate, "type")

	group.AddCommand(
		stats,
		groupReadAction("iface", "Show WAN interface state, addresses and DNS", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WWANInterface(ctx)
		}),
		setIface,
		groupReadAction("limit", "Show the monthly limit", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.RawTrafficLimit(ctx)
		}),
		setLimit,
		groupReadAction("clear-day", "Show automatic monthly reset of statistics", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.TrafficClearDay(ctx)
		}),
		setClearDay,
		calibrate,
	)
	return group
}

func runDataSetIface(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	connect, err := groupOnOffFlag(cmd, "connect")
	if err != nil {
		return err
	}
	autoConnect, err := groupOnOffFlag(cmd, "auto-connect")
	if err != nil {
		return err
	}
	roaming, err := groupOnOffFlag(cmd, "roaming")
	if err != nil {
		return err
	}
	if groupNothingChanged(connect, autoConnect, roaming) {
		return errGroupNothingToChange
	}
	settings := g5ts.WWANInterfaceSettings{Enable: connect}
	if autoConnect != nil || roaming != nil {
		current, err := client.WWANInterface(ctx)
		if err != nil {
			return err
		}
		settings.AutoConnect = autoConnect
		if settings.AutoConnect == nil && current.ConnectMode != nil {
			automatic := *current.ConnectMode == 1
			settings.AutoConnect = &automatic
		}
		settings.Roaming = roaming
		if settings.Roaming == nil {
			settings.Roaming = current.RoamEnable
		}
	}
	return client.SetWWANInterface(ctx, settings)
}

func runDataSetIFaceMF(ctx context.Context, client router.RouterClient, cmd *cobra.Command) error {
	connect, err := groupOnOffFlag(cmd, "connect")
	if err != nil {
		return err
	}
	autoConnect, err := groupOnOffFlag(cmd, "auto-connect")
	if err != nil {
		return err
	}
	roaming, err := groupOnOffFlag(cmd, "roaming")
	if err != nil {
		return err
	}
	if groupNothingChanged(connect, autoConnect, roaming) {
		return errGroupNothingToChange
	}
	if (autoConnect == nil) != (roaming == nil) {
		return fmt.Errorf("mf289f needs --auto-connect and --roaming together")
	}
	if autoConnect != nil {
		mode := router.ConnectionModeManual
		if *autoConnect {
			mode = router.ConnectionModeAuto
		}
		if err := client.SetConnectionMode(ctx, mode, *roaming); err != nil {
			return err
		}
	}
	if connect != nil {
		if *connect {
			return client.ConnectNetwork(ctx)
		}
		return client.DisconnectNetwork(ctx)
	}
	return nil
}

func runDataSetLimit(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	typeArg, err := groupStringFlag(cmd, "type")
	if err != nil {
		return err
	}
	value, err := groupUint64Flag(cmd, "value")
	if err != nil {
		return err
	}
	alert, err := groupInt64Flag(cmd, "alert")
	if err != nil {
		return err
	}
	if groupNothingChanged(state, typeArg, value, alert) {
		return errGroupNothingToChange
	}
	current, err := client.TrafficLimit(ctx)
	if err != nil {
		return err
	}
	if state != nil {
		current.Enabled = *state
	}
	if typeArg != nil {
		current.LimitType, err = groupTrafficLimitType(*typeArg)
		if err != nil {
			return err
		}
	}
	if value != nil {
		current.Value = *value
	}
	if alert != nil {
		if *alert < -2147483648 || *alert > 2147483647 {
			return fmt.Errorf("alert threshold is out of range")
		}
		current.AlertPercent = int32(*alert)
	}
	return client.SetTrafficLimit(ctx, current)
}

func runDataSetClearDay(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	var dayFlag *uint32
	if cmd.Flags().Changed("day") {
		value, err := cmd.Flags().GetUint8("day")
		if err != nil {
			return err
		}
		converted := uint32(value)
		dayFlag = &converted
	}
	if groupNothingChanged(state, dayFlag) {
		return errGroupNothingToChange
	}
	current, err := client.TrafficClearDay(ctx)
	if err != nil {
		return err
	}
	enabled := groupBool(current.Enable, false)
	if state != nil {
		enabled = *state
	}
	day := uint8(1)
	if current.ClearDay != nil && *current.ClearDay >= 1 && *current.ClearDay <= 31 {
		day = uint8(*current.ClearDay)
	}
	if dayFlag != nil {
		day = uint8(*dayFlag)
	}
	return client.SetTrafficClearDay(ctx, enabled, day)
}

func groupTrafficLimitType(value string) (g5ts.TrafficLimitType, error) {
	switch value {
	case "time":
		return g5ts.TrafficLimitTime, nil
	case "data":
		return g5ts.TrafficLimitData, nil
	default:
		return 0, fmt.Errorf("invalid limit type %q (expected time or data)", value)
	}
}
