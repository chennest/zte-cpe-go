package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/1zun4/zte-cpe-go/pkg/router"
	"github.com/spf13/cobra"
)

// NewGroupCommands builds the Rust-compatible <group> <action> command tree.
// The caller owns registration; in particular, this function has no init side
// effects and can be used without changing the legacy top-level commands.
func NewGroupCommands() []*cobra.Command {
	return []*cobra.Command{
		newSMSGroupCommand(),
		newNetworkGroupCommand(),
		newDataGroupCommand(),
		newAPNGroupCommand(),
		newSIMGroupCommand(),
		newDeviceGroupCommand(),
		newLANGroupCommand(),
		newFirewallGroupCommand(),
		newQoSGroupCommand(),
		newParentalGroupCommand(),
		newDDNSGroupCommand(),
		newDiagnosticsGroupCommand(),
		newWLANGroupCommand(),
		newMeshGroupCommand(),
		newWebGroupCommand(),
		newTimeGroupCommand(),
		newVPNGroupCommand(),
		newVoIPGroupCommand(),
		newUpdateGroupCommand(),
		newSystemGroupCommand(),
	}
}

func newGroupCommand(name, short string) *cobra.Command {
	cmd := &cobra.Command{Use: name, Short: short, Args: cobra.NoArgs}
	flags := cmd.PersistentFlags()
	// Several actions already use --type, --url or --password for their payload.
	flags.StringP("router-type", "t", "", "Router type (mf289f or g5ts), or ZTE_TYPE")
	flags.StringP("router-url", "u", "", "Router URL, or ZTE_URL")
	flags.StringP("router-password", "p", "", "Router password, or ZTE_PASSWORD")
	return cmd
}

func groupSetting(cmd *cobra.Command, name, env string) string {
	if flag := cmd.Flag(name); flag != nil && flag.Changed {
		return flag.Value.String()
	}
	return os.Getenv(env)
}

func groupRouterType(cmd *cobra.Command) string {
	return groupSetting(cmd, "router-type", "ZTE_TYPE")
}

// groupWithClient performs the same login/action/logout sequence as the Rust
// CLI. An action error takes precedence; otherwise a logout error is returned.
func groupWithClient(cmd *cobra.Command, action func(context.Context, router.RouterClient) error) (result error) {
	model := groupRouterType(cmd)
	url := groupSetting(cmd, "router-url", "ZTE_URL")
	secret := groupSetting(cmd, "router-password", "ZTE_PASSWORD")
	var missing []string
	if model == "" {
		missing = append(missing, "--router-type/ZTE_TYPE")
	}
	if url == "" {
		missing = append(missing, "--router-url/ZTE_URL")
	}
	if secret == "" {
		missing = append(missing, "--router-password/ZTE_PASSWORD")
	}
	if len(missing) != 0 {
		return fmt.Errorf("missing router connection settings: %s", strings.Join(missing, ", "))
	}
	client, err := newRouterClient(model, url)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	if err := client.Login(ctx, secret); err != nil {
		return fmt.Errorf("failed to login to %s at %s: %w", model, url, err)
	}
	defer func() {
		if err := client.Logout(ctx); err != nil && result == nil {
			result = fmt.Errorf("command completed, but logout failed: %w", err)
		}
	}()
	return action(ctx, client)
}

func groupWithG5TS(cmd *cobra.Command, action func(context.Context, *g5ts.G5tsClient) error) error {
	return groupWithClient(cmd, func(ctx context.Context, client router.RouterClient) error {
		g5, ok := client.(*g5ts.G5tsClient)
		if !ok {
			return fmt.Errorf("not supported on %s", groupRouterType(cmd))
		}
		return action(ctx, g5)
	})
}

func groupAction(use, short string, action func(context.Context, *g5ts.G5tsClient, *cobra.Command, []string) error) *cobra.Command {
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return groupWithG5TS(cmd, func(ctx context.Context, client *g5ts.G5tsClient) error {
			return action(ctx, client, cmd, args)
		})
	}
	return cmd
}

func groupReadAction(use, short string, read func(context.Context, *g5ts.G5tsClient) (any, error)) *cobra.Command {
	cmd := groupAction(use, short, func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
		pretty, err := cmd.Flags().GetBool("pretty")
		if err != nil {
			return err
		}
		value, err := read(ctx, client)
		if err != nil {
			return err
		}
		return groupPrintJSON(cmd, value, pretty)
	})
	cmd.Flags().Bool("pretty", false, "Pretty-print JSON output")
	return cmd
}

func groupWriteAction(use, short string, args cobra.PositionalArgs, write func(context.Context, *g5ts.G5tsClient, *cobra.Command, []string) error) *cobra.Command {
	cmd := groupAction(use, short, func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
		if err := write(ctx, client, cmd, args); err != nil {
			return err
		}
		return groupOK(cmd)
	})
	cmd.Args = args
	return cmd
}

func groupOK(cmd *cobra.Command) error {
	_, err := fmt.Fprintln(cmd.OutOrStdout(), "ok")
	return err
}

func groupPrintJSON(cmd *cobra.Command, value any, pretty bool) error {
	var (
		data []byte
		err  error
	)
	if pretty {
		data, err = json.MarshalIndent(value, "", "  ")
	} else {
		data, err = json.Marshal(value)
	}
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
	return err
}

func groupParseOnOff(value string) (bool, error) {
	switch value {
	case "on":
		return true, nil
	case "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid value %q (expected on or off)", value)
	}
}

func groupOnOffFlag(cmd *cobra.Command, name string) (*bool, error) {
	if !cmd.Flags().Changed(name) {
		return nil, nil
	}
	value, err := cmd.Flags().GetString(name)
	if err != nil {
		return nil, err
	}
	parsed, err := groupParseOnOff(value)
	if err != nil {
		return nil, fmt.Errorf("--%s: %w", name, err)
	}
	return &parsed, nil
}

func groupOnOffArg(value string) (bool, error) {
	parsed, err := groupParseOnOff(value)
	if err != nil {
		return false, fmt.Errorf("state: %w", err)
	}
	return parsed, nil
}

func groupStringFlag(cmd *cobra.Command, name string) (*string, error) {
	if !cmd.Flags().Changed(name) {
		return nil, nil
	}
	value, err := cmd.Flags().GetString(name)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func groupUint32Flag(cmd *cobra.Command, name string) (*uint32, error) {
	if !cmd.Flags().Changed(name) {
		return nil, nil
	}
	value, err := cmd.Flags().GetUint32(name)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func groupUint64Flag(cmd *cobra.Command, name string) (*uint64, error) {
	if !cmd.Flags().Changed(name) {
		return nil, nil
	}
	value, err := cmd.Flags().GetUint64(name)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func groupInt64Flag(cmd *cobra.Command, name string) (*int64, error) {
	if !cmd.Flags().Changed(name) {
		return nil, nil
	}
	value, err := cmd.Flags().GetInt64(name)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func groupEnum(value string, allowed ...string) (string, error) {
	for _, candidate := range allowed {
		if value == candidate {
			return value, nil
		}
	}
	return "", fmt.Errorf("invalid value %q (expected one of %s)", value, strings.Join(allowed, ", "))
}

func groupString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func groupBool(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

func groupUint64(value *uint64) uint32 {
	if value == nil || *value > uint64(^uint32(0)) {
		return 0
	}
	return uint32(*value)
}

func groupStringPointer(value string) *string { return &value }

func groupUint64IDs(args []string) ([]uint64, error) {
	ids := make([]uint64, len(args))
	for i, arg := range args {
		id, err := strconv.ParseUint(arg, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid message ID %q: %w", arg, err)
		}
		ids[i] = id
	}
	return ids, nil
}

func groupNothingChanged(changed ...any) bool {
	for _, value := range changed {
		switch v := value.(type) {
		case *string:
			if v != nil {
				return false
			}
		case *bool:
			if v != nil {
				return false
			}
		case *uint32:
			if v != nil {
				return false
			}
		case *uint64:
			if v != nil {
				return false
			}
		case *int64:
			if v != nil {
				return false
			}
		case []string:
			if len(v) != 0 {
				return false
			}
		default:
			panic(fmt.Sprintf("unsupported option type %T", value))
		}
	}
	return true
}

var errGroupNothingToChange = errors.New("nothing to change")

func groupRequired(cmd *cobra.Command, names ...string) {
	for _, name := range names {
		_ = cmd.MarkFlagRequired(name)
	}
}
