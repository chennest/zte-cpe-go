package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newAPNGroupCommand() *cobra.Command {
	group := newGroupCommand("apn", "APN profiles (automatic and manual)")

	add := groupAction("add", "Add a manual profile and print its ID", runAPNAdd)
	add.Flags().String("name", "", "Profile name")
	add.Flags().String("apn", "", "APN address")
	add.Flags().String("pdp", "ipv4v6", "PDP type (ipv4, ipv6, ipv4v6)")
	add.Flags().String("auth", "none", "Authentication (none, pap, chap)")
	add.Flags().String("username", "", "APN username")
	add.Flags().String("password", "", "APN password")
	add.Flags().Bool("activate", false, "Switch to manual mode and use the new profile")
	groupRequired(add, "name", "apn")

	modify := groupWriteAction("modify [id]", "Change a manual profile", cobra.ExactArgs(1), runAPNModify)
	modify.Flags().String("name", "", "Profile name")
	modify.Flags().String("apn", "", "APN address")
	modify.Flags().String("pdp", "", "PDP type (ipv4, ipv6, ipv4v6)")
	modify.Flags().String("auth", "", "Authentication (none, pap, chap)")
	modify.Flags().String("username", "", "APN username")
	modify.Flags().String("password", "", "APN password")

	group.AddCommand(
		groupReadAction("list", "Show APN mode and all automatic and manual profiles", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.GetAPNSettings(ctx)
		}),
		groupReadAction("active", "Show the APN in use", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.ActiveAPN(ctx)
		}),
		add,
		modify,
		groupWriteAction("delete [id]", "Delete a manual profile", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.DeleteManualAPN(ctx, args[0])
			}),
		groupWriteAction("use [profile]", "Use automatic profiles (auto) or a manual profile by ID", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				if strings.EqualFold(args[0], "auto") {
					return client.SelectAPN(ctx, nil)
				}
				return client.SelectAPN(ctx, &args[0])
			}),
	)
	return group
}

func groupAPNPDP(value string) (int32, error) {
	switch value {
	case "ipv4":
		return 1, nil
	case "ipv6":
		return 2, nil
	case "ipv4v6":
		return 3, nil
	default:
		return 0, fmt.Errorf("invalid PDP type %q (expected ipv4, ipv6 or ipv4v6)", value)
	}
}

func groupAPNAuth(value string) (int32, error) {
	switch value {
	case "none":
		return 0, nil
	case "pap":
		return 1, nil
	case "chap":
		return 2, nil
	default:
		return 0, fmt.Errorf("invalid authentication %q (expected none, pap or chap)", value)
	}
}

func runAPNAdd(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	flags := cmd.Flags()
	name, _ := flags.GetString("name")
	apn, _ := flags.GetString("apn")
	username, _ := flags.GetString("username")
	profilePassword, _ := flags.GetString("password")
	pdpArg, _ := flags.GetString("pdp")
	authArg, _ := flags.GetString("auth")
	pdp, err := groupAPNPDP(pdpArg)
	if err != nil {
		return err
	}
	auth, err := groupAPNAuth(authArg)
	if err != nil {
		return err
	}
	id, err := client.AddManualAPN(ctx, &g5ts.ManualAPN{
		ProfileName: name, APN: apn, PDPType: pdp, AuthMode: auth,
		Username: username, Password: profilePassword,
	})
	if err != nil {
		return err
	}
	activate, err := flags.GetBool("activate")
	if err != nil {
		return err
	}
	if activate {
		if err := client.SelectAPN(ctx, &id); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), id)
	return err
}

func runAPNModify(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
	name, err := groupStringFlag(cmd, "name")
	if err != nil {
		return err
	}
	apn, err := groupStringFlag(cmd, "apn")
	if err != nil {
		return err
	}
	pdpArg, err := groupStringFlag(cmd, "pdp")
	if err != nil {
		return err
	}
	authArg, err := groupStringFlag(cmd, "auth")
	if err != nil {
		return err
	}
	username, err := groupStringFlag(cmd, "username")
	if err != nil {
		return err
	}
	profilePassword, err := groupStringFlag(cmd, "password")
	if err != nil {
		return err
	}
	if groupNothingChanged(name, apn, pdpArg, authArg, username, profilePassword) {
		return errGroupNothingToChange
	}
	id := args[0]
	entries, err := client.ManualAPNs(ctx)
	if err != nil {
		return err
	}
	var current *g5ts.APNEntry
	for i := range entries {
		if entries[i].ProfileID != nil && *entries[i].ProfileID == id {
			current = &entries[i]
			break
		}
	}
	if current == nil {
		return fmt.Errorf("no manual APN profile %q", id)
	}
	profile := g5ts.ManualAPNFromEntry(current)
	changed := false
	if name != nil {
		profile.ProfileName, changed = *name, true
	}
	if apn != nil {
		profile.APN, changed = *apn, true
	}
	if pdpArg != nil {
		profile.PDPType, err = groupAPNPDP(*pdpArg)
		if err != nil {
			return err
		}
		changed = true
	}
	if authArg != nil {
		profile.AuthMode, err = groupAPNAuth(*authArg)
		if err != nil {
			return err
		}
		changed = true
	}
	if username != nil {
		profile.Username, changed = *username, true
	}
	if profilePassword != nil {
		profile.Password, changed = *profilePassword, true
	}
	if !changed {
		return errGroupNothingToChange
	}
	return client.ModifyManualAPN(ctx, id, &profile)
}
