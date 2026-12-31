package cmd

import (
	"context"
	"fmt"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newWebGroupCommand() *cobra.Command {
	group := newGroupCommand("web", "Web UI account, language, flags and session info")

	changePassword := groupWriteAction("change-password", "Change the web UI password", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			oldPassword, _ := cmd.Flags().GetString("old")
			newPassword, _ := cmd.Flags().GetString("new")
			if newPassword == "" {
				return fmt.Errorf("new password must not be empty")
			}
			return client.ChangeWebPassword(ctx, oldPassword, newPassword)
		})
	changePassword.Flags().String("old", "", "Current password")
	changePassword.Flags().String("new", "", "New password")
	groupRequired(changePassword, "old", "new")

	finish := groupWriteAction("finish-quick-settings", "Mark first-run quick setup as done", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			newPassword, err := groupStringFlag(cmd, "new-password")
			if err != nil {
				return err
			}
			return client.FinishQuickSettings(ctx, newPassword)
		})
	finish.Flags().String("new-password", "", "Also set a new web UI password")

	group.AddCommand(
		groupReadAction("info", "Show session and login state", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WebInfo(ctx)
		}),
		changePassword,
		groupWriteAction("developer-login [developer-password]", "Unlock developer options for this session", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.DeveloperOptionsLogin(ctx, args[0])
			}),
		groupReadAction("language", "Show the web UI language", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WebLanguage(ctx)
		}),
		groupWriteAction("set-language [language]", "Set the web UI language", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.SetWebLanguage(ctx, args[0])
			}),
		groupReadAction("privacy-flag", "Show whether the privacy note has been read", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WebPrivacyReadFlag(ctx)
		}),
		groupWriteAction("set-privacy-flag [state]", "Set the privacy note read flag", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				read, err := groupOnOffArg(args[0])
				if err != nil {
					return err
				}
				return client.SetWebPrivacyReadFlag(ctx, read)
			}),
		groupReadAction("quick-settings-flag", "Show whether first-run quick setup is done", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.WebQuickSettingsInitFlag(ctx)
		}),
		finish,
	)
	return group
}

func newUpdateGroupCommand() *cobra.Command {
	group := newGroupCommand("update", "Firmware updates (FOTA)")

	check := groupWriteAction("check", "Check for a new firmware", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			all, _ := cmd.Flags().GetBool("all-nodes")
			if all {
				return client.CheckNewVersionAllNodes(ctx)
			}
			return client.CheckNewVersion(ctx)
		})
	check.Flags().Bool("all-nodes", false, "Check every mesh node")

	install := groupWriteAction("install", "Download and install the offered firmware", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				return fmt.Errorf("installing a firmware update reboots the router; pass --yes to confirm")
			}
			all, _ := cmd.Flags().GetBool("all-nodes")
			if all {
				return client.ConfirmUpdateDownloadAllNodes(ctx)
			}
			return client.ConfirmUpdateDownload(ctx)
		})
	install.Flags().Bool("all-nodes", false, "Update every mesh node")
	install.Flags().Bool("yes", false, "Confirm firmware installation")

	meshVersions := groupAction("mesh-versions", "Show firmware versions of all mesh nodes", func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		refresh, _ := cmd.Flags().GetBool("refresh")
		if refresh {
			if err := client.RefreshMeshVersionInfo(ctx); err != nil {
				return err
			}
		}
		config, err := client.UpdateConfig(ctx)
		if err != nil {
			return err
		}
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, config.MeshNodes(), pretty)
	})
	meshVersions.Flags().Bool("refresh", false, "Ask nodes to refresh version info first")
	meshVersions.Flags().Bool("pretty", false, "Pretty-print JSON output")

	settings := groupAction("settings", "Show or change automatic update settings", runUpdateSettings)
	settings.Flags().String("auto", "", "Automatic update checks (on or off)")
	settings.Flags().String("roaming", "", "Allow updates while roaming (on or off)")
	settings.Flags().Bool("pretty", false, "Pretty-print JSON output")

	group.AddCommand(
		check, install,
		groupWriteAction("cancel", "Decline or postpone the offered firmware", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.CancelUpdateDownload(ctx)
			}),
		meshVersions,
		groupReadAction("result", "Show result of the last update", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.UpdateResult(ctx)
		}),
		groupWriteAction("clear-result", "Clear result of the last update", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.ClearUpdateResult(ctx)
			}),
		settings,
	)
	return group
}

func runUpdateSettings(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	automatic, err := groupOnOffFlag(cmd, "auto")
	if err != nil {
		return err
	}
	roaming, err := groupOnOffFlag(cmd, "roaming")
	if err != nil {
		return err
	}
	config, err := client.UpdateConfig(ctx)
	if err != nil {
		return err
	}
	if groupNothingChanged(automatic, roaming) {
		pretty, _ := cmd.Flags().GetBool("pretty")
		return groupPrintJSON(cmd, config, pretty)
	}
	if automatic == nil {
		if config.DMUpdateMode == nil {
			return fmt.Errorf("current update mode unknown; pass --auto")
		}
		automatic = config.DMUpdateMode
	}
	if err := client.SetUpdateMode(ctx, *automatic, roaming); err != nil {
		return err
	}
	return groupOK(cmd)
}
