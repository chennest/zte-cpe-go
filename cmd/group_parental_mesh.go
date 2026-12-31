package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newParentalGroupCommand() *cobra.Command {
	group := newGroupCommand("parental", "Parental control")

	add := groupWriteAction("add [mac]", "Add an access time rule", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			days, _ := cmd.Flags().GetStringSlice("days")
			start, _ := cmd.Flags().GetString("start")
			stop, _ := cmd.Flags().GetString("stop")
			enabled, err := groupOnOffArg(cmd.Flag("state").Value.String())
			if err != nil {
				return err
			}
			return client.ParentalAddRule(ctx, args[0], g5ts.PctrlSchedule{Weekdays: days, Start: start, Stop: stop, Enabled: enabled})
		})
	add.Flags().StringSlice("days", nil, "Days, e.g. Mon,Tue,Sat")
	add.Flags().String("start", "", "Start time (HH:MM)")
	add.Flags().String("stop", "", "Stop time (HH:MM)")
	add.Flags().String("state", "on", "Rule state (on or off)")
	groupRequired(add, "days", "start", "stop")

	modify := groupWriteAction("modify [mac] [section]", "Change an access time rule", cobra.ExactArgs(2), runParentalModify)
	modify.Flags().StringSlice("days", nil, "Days, e.g. Mon,Tue,Sat")
	modify.Flags().String("start", "", "Start time (HH:MM)")
	modify.Flags().String("stop", "", "Stop time (HH:MM)")
	modify.Flags().String("state", "", "Rule state (on or off)")

	group.AddCommand(
		groupReadAction("devices", "List MAC addresses that have access time rules", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.ParentalMACs(ctx)
		}),
		groupAction("rules [mac]", "List access time rules of a device", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			rules, err := client.ParentalRules(ctx, args[0])
			if err != nil {
				return err
			}
			pretty, _ := cmd.Flags().GetBool("pretty")
			return groupPrintJSON(cmd, rules, pretty)
		}),
		add, modify,
		groupWriteAction("delete [section]", "Delete an access time rule by section name", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.ParentalDeleteRule(ctx, args[0])
			}),
		groupWriteAction("clear [mac]", "Delete all access time rules of a device", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.ParentalClear(ctx, args[0])
			}),
	)
	rules := findDirectSubcommand(group, "rules")
	rules.Args = cobra.ExactArgs(1)
	rules.Flags().Bool("pretty", false, "Pretty-print JSON output")
	return group
}

func findDirectSubcommand(group *cobra.Command, name string) *cobra.Command {
	for _, cmd := range group.Commands() {
		if cmd.Name() == name {
			return cmd
		}
	}
	panic("missing command " + name)
}

func runParentalModify(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	mac, section := args[0], args[1]
	var days []string
	daysChanged := cmd.Flags().Changed("days")
	if daysChanged {
		var err error
		days, err = cmd.Flags().GetStringSlice("days")
		if err != nil {
			return err
		}
	}
	start, err := groupStringFlag(cmd, "start")
	if err != nil {
		return err
	}
	stop, err := groupStringFlag(cmd, "stop")
	if err != nil {
		return err
	}
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	if !daysChanged && groupNothingChanged(start, stop, state) {
		return errGroupNothingToChange
	}
	rules, err := client.ParentalRules(ctx, mac)
	if err != nil {
		return err
	}
	var current *g5ts.PctrlRule
	for i := range rules {
		if rules[i].Section == section {
			current = &rules[i]
			break
		}
	}
	if current == nil {
		return fmt.Errorf("no rule %s for %s", section, mac)
	}
	if !daysChanged && current.Weekdays != nil {
		days = strings.Fields(*current.Weekdays)
	}
	schedule := g5ts.PctrlSchedule{
		Weekdays: days, Start: groupString(current.StartTime), Stop: groupString(current.StopTime),
		Enabled: groupBool(current.Enabled, true),
	}
	if start != nil {
		schedule.Start = *start
	}
	if stop != nil {
		schedule.Stop = *stop
	}
	if state != nil {
		schedule.Enabled = *state
	}
	return client.ParentalModifyRule(ctx, mac, section, schedule)
}

func newMeshGroupCommand() *cobra.Command {
	group := newGroupCommand("mesh", "Mesh network and LEDs")

	reboot := groupWriteAction("reboot-node [mac]", "Reboot a mesh node", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("this reboots mesh node %s; pass --yes to confirm", args[0])
			}
			return client.MeshRebootNode(ctx, args[0])
		})
	reboot.Flags().Bool("yes", false, "Confirm mesh node reboot")
	remove := groupWriteAction("remove-node [mac]", "Remove a mesh node and reset it", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("this removes and resets mesh node %s; pass --yes to confirm", args[0])
			}
			return client.MeshRemoveNode(ctx, args[0])
		})
	remove.Flags().Bool("yes", false, "Confirm mesh node removal")

	night := groupWriteAction("set-night-mode", "Change this device's night mode schedule", cobra.NoArgs, runMeshSetNightMode)
	night.Flags().String("state", "", "Night mode (on or off)")
	night.Flags().String("start", "", "Start time (HH:MM)")
	night.Flags().String("end", "", "End time (HH:MM)")

	nodeNight := groupWriteAction("set-node-night-mode [mac]", "Change night mode of a mesh node", cobra.ExactArgs(1), runMeshSetNodeNightMode)
	nodeNight.Flags().String("type", "re", "Node type (cap or re)")
	nodeNight.Flags().String("state", "", "Night mode (on or off)")
	nodeNight.Flags().String("start", "", "Start time (HH:MM)")
	nodeNight.Flags().String("end", "", "End time (HH:MM)")
	nodeNight.Flags().String("name", "", "Device name (default: current)")

	group.AddCommand(
		reboot, remove,
		groupReadAction("night-mode", "Show this device's night mode schedule", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.NightMode(ctx)
		}),
		night,
		groupReadAction("nodes-night-mode", "Show night mode settings of mesh agents", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.LEDMeshSettings(ctx)
		}),
		nodeNight,
	)
	return group
}

func runMeshSetNightMode(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	startArg, err := groupStringFlag(cmd, "start")
	if err != nil {
		return err
	}
	endArg, err := groupStringFlag(cmd, "end")
	if err != nil {
		return err
	}
	current, err := client.NightMode(ctx)
	if err != nil {
		return err
	}
	enabled := groupBool(current.Enabled, false)
	if state != nil {
		enabled = *state
	}
	start, end := "22:00", "07:00"
	if current.StartTime != nil {
		start = *current.StartTime
	}
	if current.EndTime != nil {
		end = *current.EndTime
	}
	if startArg != nil {
		start = *startArg
	}
	if endArg != nil {
		end = *endArg
	}
	return client.SetNightMode(ctx, enabled, &start, &end)
}

func runMeshSetNodeNightMode(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	nodeType, err := groupEnum(cmd.Flag("type").Value.String(), "cap", "re")
	if err != nil {
		return err
	}
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	start, err := groupStringFlag(cmd, "start")
	if err != nil {
		return err
	}
	end, err := groupStringFlag(cmd, "end")
	if err != nil {
		return err
	}
	name, err := groupStringFlag(cmd, "name")
	if err != nil {
		return err
	}
	mac := args[0]
	settings, err := client.LEDMeshSettings(ctx)
	if err != nil {
		return err
	}
	var current *g5ts.MeshNodeNightMode
	for i := range settings.MeshInfoList {
		node := &settings.MeshInfoList[i]
		if node.MACAddress != nil && strings.EqualFold(*node.MACAddress, mac) {
			current = node
			break
		}
	}
	missing := func(what string) error { return fmt.Errorf("node %s not listed; --%s is required", mac, what) }
	result := g5ts.MeshNodeNightModeSettings{NodeType: g5ts.MeshNodeType(nodeType), MACAddress: mac}
	if state != nil {
		result.Enabled = *state
	} else if current != nil && current.NightModeSwitch != nil {
		result.Enabled = *current.NightModeSwitch
	} else {
		return missing("state")
	}
	if start != nil {
		result.Start = *start
	} else if current != nil && current.NightModeStartTime != nil {
		result.Start = *current.NightModeStartTime
	} else {
		return missing("start")
	}
	if end != nil {
		result.End = *end
	} else if current != nil && current.NightModeEndTime != nil {
		result.End = *current.NightModeEndTime
	} else {
		return missing("end")
	}
	if name != nil {
		result.DeviceName = *name
	} else if current != nil && current.DeviceName != nil {
		result.DeviceName = *current.DeviceName
	} else {
		return missing("name")
	}
	return client.SetMeshNodeNightMode(ctx, result)
}
