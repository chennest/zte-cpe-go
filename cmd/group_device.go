package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newDeviceGroupCommand() *cobra.Command {
	group := newGroupCommand("device", "Device info, power, backup/restore and schedules")

	powerOff := groupWriteAction("power-off", "Power the router off", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("this powers the router off; pass --yes to confirm")
			}
			return client.PowerOff(ctx)
		})
	powerOff.Flags().Bool("yes", false, "Confirm power off")

	factoryReset := groupWriteAction("factory-reset", "Reset to factory defaults", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("this resets all settings to factory defaults; pass --yes to confirm")
			}
			return client.FactoryReset(ctx)
		})
	factoryReset.Flags().Bool("yes", false, "Confirm factory reset")

	get := groupAction("get [keys...]", "Read raw device manager values", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
		values, err := client.DeviceManagerInfo(ctx, args)
		if err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, values, pretty)
	})
	get.Args = cobra.MinimumNArgs(1)
	get.Flags().Bool("pretty", false, "Pretty-print JSON output")

	fastBoot := groupWriteAction("set-fast-boot [state]", "Enable or disable fast boot", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			enabled, err := groupOnOffArg(args[0])
			if err != nil {
				return err
			}
			return client.SetFastBoot(ctx, enabled)
		})

	schedule := groupWriteAction("set-reboot-schedule", "Change the reboot schedule", cobra.NoArgs, runDeviceSetRebootSchedule)
	schedule.Flags().String("state", "", "Schedule state (on or off)")
	schedule.Flags().String("mode", "", "Schedule mode (weekly or interval)")
	schedule.Flags().Int64("weekday", 0, "0 = Sunday ... 6 = Saturday")
	schedule.Flags().Int64("days", 0, "Interval in days (1-30)")
	schedule.Flags().String("time", "", "HH:MM for the selected mode")
	schedule.Flags().Int64("window", 0, "Start hour of the two-hour reboot window (0, 2, ..., 22)")

	backup := groupAction("backup", "Download the configuration backup", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		output, _ := cmd.Flags().GetString("output")
		data, err := client.DownloadConfigBackup(ctx)
		if err != nil {
			return err
		}
		if err := os.WriteFile(output, data, 0o666); err != nil {
			return fmt.Errorf("failed to write %s: %w", output, err)
		}
		return groupOK(cmd)
	})
	backup.Flags().StringP("output", "o", "", "Output file")
	groupRequired(backup, "output")

	restore := groupWriteAction("restore [file]", "Upload and apply a configuration backup (router reboots)", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("this replaces the router configuration and reboots it; pass --yes to confirm")
			}
			data, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("failed to read %s: %w", args[0], err)
			}
			name := filepath.Base(args[0])
			if name == "." || name == string(filepath.Separator) || name == "" {
				name = "back_parameter"
			}
			return client.RestoreConfigBackup(ctx, name, data)
		})
	restore.Flags().Bool("yes", false, "Confirm configuration restore")

	group.AddCommand(
		groupReadAction("version", "Show firmware and hardware versions", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.VersionInfo(ctx)
		}),
		groupWriteAction("reboot", "Reboot the router", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.RebootDevice(ctx)
			}),
		powerOff, factoryReset,
		groupReadAction("temperature", "Show overheating status (data rate limit level)", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.HighTempStatus(ctx)
		}),
		get,
		groupReadAction("fast-boot", "Show the fast boot setting", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.PowerSettings(ctx)
		}),
		fastBoot,
		groupReadAction("reboot-schedule", "Show the reboot schedule", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.RebootSchedule(ctx)
		}),
		schedule, backup, restore,
	)
	return group
}

func runDeviceSetRebootSchedule(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	mode, err := groupStringFlag(cmd, "mode")
	if err != nil {
		return err
	}
	weekday, err := groupInt64Flag(cmd, "weekday")
	if err != nil {
		return err
	}
	days, err := groupInt64Flag(cmd, "days")
	if err != nil {
		return err
	}
	timeArg, err := groupStringFlag(cmd, "time")
	if err != nil {
		return err
	}
	window, err := groupInt64Flag(cmd, "window")
	if err != nil {
		return err
	}
	schedule, err := client.RebootSchedule(ctx)
	if err != nil {
		return err
	}
	if state != nil {
		schedule.RebootScheduleEnable = state
	}
	if mode != nil {
		selection, err := groupEnum(*mode, "weekly", "interval")
		if err != nil {
			return err
		}
		value := int64(1)
		if selection == "interval" {
			value = 2
		}
		schedule.RebootScheduleMode = &value
	}
	if weekday != nil {
		schedule.RebootDOW = weekday
	}
	if days != nil {
		schedule.RebootDOD = days
	}
	weekly := schedule.RebootScheduleMode == nil || *schedule.RebootScheduleMode != 2
	if timeArg != nil {
		normalized, err := g5ts.NormalizeHHMM(*timeArg)
		if err != nil {
			return err
		}
		hour, err := strconv.ParseInt(normalized[:2], 10, 64)
		if err != nil {
			return err
		}
		minute, err := strconv.ParseInt(normalized[3:], 10, 64)
		if err != nil {
			return err
		}
		if weekly {
			schedule.RebootHour1, schedule.RebootMin1 = &hour, &minute
		} else {
			schedule.RebootHour2, schedule.RebootMin2 = &hour, &minute
		}
	}
	if window != nil {
		if *window%2 != 0 {
			return fmt.Errorf("window must be an even hour (0, 2, ..., 22)")
		}
		if weekly {
			schedule.RebootTimeframeHours1 = window
		} else {
			schedule.RebootTimeframeHours2 = window
		}
	}
	return client.SetRebootSchedule(ctx, schedule)
}
