package cmd

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newDDNSGroupCommand() *cobra.Command {
	group := newGroupCommand("ddns", "Dynamic DNS")
	set := groupWriteAction("set", "Change DDNS settings; unset options keep their current value", cobra.NoArgs, runDDNSSet)
	set.Flags().String("state", "", "DDNS state (on or off)")
	set.Flags().String("mode", "", "DDNS mode (auto or manual)")
	set.Flags().String("provider", "", "Provider, e.g. dyndns.org or no-ip.com")
	set.Flags().String("account", "", "DDNS account")
	set.Flags().String("password", "", "DDNS password")
	set.Flags().String("domain", "", "DDNS domain")
	set.Flags().String("hash", "", "Update hash (freedns.afraid.org only)")
	group.AddCommand(
		groupReadAction("show", "Show DDNS settings and status (credentials decrypted)", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.DDNSInfo(ctx)
		}),
		set,
	)
	return group
}

func runDDNSSet(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	state, err := groupOnOffFlag(cmd, "state")
	if err != nil {
		return err
	}
	mode, err := groupStringFlag(cmd, "mode")
	if err != nil {
		return err
	}
	provider, err := groupStringFlag(cmd, "provider")
	if err != nil {
		return err
	}
	account, err := groupStringFlag(cmd, "account")
	if err != nil {
		return err
	}
	ddnsPassword, err := groupStringFlag(cmd, "password")
	if err != nil {
		return err
	}
	domain, err := groupStringFlag(cmd, "domain")
	if err != nil {
		return err
	}
	hash, err := groupStringFlag(cmd, "hash")
	if err != nil {
		return err
	}
	current, err := client.DDNSInfo(ctx)
	if err != nil {
		return err
	}
	settings := g5ts.DDNSSettings{
		Enabled: current.Enabled, Mode: groupString(current.Mode), Service: groupString(current.Service),
		Account: current.Account, Password: current.Password, Domain: groupString(current.Domain), Hash: groupString(current.Hash),
	}
	if settings.Mode == "" {
		settings.Mode = "auto"
	}
	if state != nil {
		settings.Enabled = *state
	}
	if mode != nil {
		value, err := groupEnum(*mode, "auto", "manual")
		if err != nil {
			return err
		}
		settings.Mode = value
	}
	if provider != nil {
		settings.Service = *provider
	}
	if account != nil {
		settings.Account = *account
	}
	if ddnsPassword != nil {
		settings.Password = *ddnsPassword
	}
	if domain != nil {
		settings.Domain = *domain
	}
	if hash != nil {
		settings.Hash = *hash
	}
	if settings.Enabled {
		if settings.Service == "" {
			return fmt.Errorf("--provider is required")
		}
		if len(current.Providers) != 0 && !slices.Contains(current.Providers, settings.Service) {
			return fmt.Errorf("unknown provider, expected one of %s", strings.Join(current.Providers, ", "))
		}
		if settings.Domain == "" {
			return fmt.Errorf("--domain is required")
		}
	}
	return client.DDNSSet(ctx, &settings)
}

func newQoSGroupCommand() *cobra.Command {
	group := newGroupCommand("qos", "Quality of service")
	set := groupWriteAction("set", "Change QoS settings; unset options keep their current value", cobra.NoArgs, runQoSSet)
	set.Flags().String("upload-rate", "", "Upload rate")
	set.Flags().String("upload-unit", "", "Raw upload unit code")
	set.Flags().String("download-rate", "", "Download rate")
	set.Flags().String("download-unit", "", "Raw download unit code")
	set.Flags().String("smart", "", "Smart QoS (on or off)")
	set.Flags().String("smart-type", "", "Raw smart QoS priority type")
	group.AddCommand(
		groupReadAction("show", "Show QoS settings (empty if firmware has none)", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.QoSSettings(ctx)
		}),
		set,
	)
	return group
}

func runQoSSet(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	current, err := client.QoSSettings(ctx)
	if err != nil {
		return err
	}
	settings := current
	for _, item := range []struct {
		name   string
		target **string
	}{
		{"upload-rate", &settings.UploadTotalLimitRate},
		{"upload-unit", &settings.UploadTotalLimitUnit},
		{"download-rate", &settings.DownloadTotalLimitRate},
		{"download-unit", &settings.DownloadTotalLimitUnit},
		{"smart-type", &settings.QoSSmartPriorityType},
	} {
		value, err := groupStringFlag(cmd, item.name)
		if err != nil {
			return err
		}
		if value != nil {
			*item.target = value
		}
	}
	smart, err := groupOnOffFlag(cmd, "smart")
	if err != nil {
		return err
	}
	if smart != nil {
		value := "0"
		if *smart {
			value = "1"
		}
		settings.QoSSmartSwitch = &value
	}
	return client.QoSSetSettings(ctx, &settings)
}
