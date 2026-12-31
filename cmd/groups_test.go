package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
)

func TestRustGroupCommandsAreRegistered(t *testing.T) {
	// CLI action names in zte-cpe-rs 2.1.0 (management groups only).
	wanted := map[string]string{
		"apn":         "active add delete list modify use",
		"data":        "calibrate clear-day iface limit set-clear-day set-iface set-limit stats",
		"ddns":        "set show",
		"device":      "backup factory-reset fast-boot get power-off reboot reboot-schedule restore set-fast-boot set-reboot-schedule temperature version",
		"diagnostics": "capture-status check-license clear-key-log clear-ping clear-traceroute download-key-logs key-log modem-log ping ping-log set-after-sales-log set-syslog-level set-watchdog syslog tcpdump-start tcpdump-stop traceroute traceroute-log watchdog",
		"firewall":    "add-filter add-forward add-mapping add-url-filter config delete-filters delete-forwards delete-mappings delete-url-filters filters forwards mappings set-dmz set-filter set-forwarding set-guest-isolation set-mapping set-nat set-remote-access set-sip-alg set-upnp url-filters wifi-isolate",
		"lan":         "add-lease arp counts delete-leases devices forget-offline hostnames leases mtu pppoe-move set-cable set-dns set-hostname set-mac-ip-binding set-wan-source settings status uci wan",
		"mesh":        "night-mode nodes-night-mode reboot-node remove-node set-night-mode set-node-night-mode",
		"network":     "antenna bands delete-record detect detect-cancel detect-progress info lock-lte lock-nr-cell lock-nr-nsa lock-nr-sa records register rename-record scan set-antenna set-mode unlock",
		"parental":    "add clear delete devices modify rules",
		"qos":         "set show",
		"sim":         "change-pin device-info info pin pin-lock puk simlock-trials unlock",
		"system":      "app-install app-remove apps nfc sales-register sleep thermal tr069 user-improv",
		"time":        "dst mode now set-auto set-manual settings status sync-state",
		"update":      "cancel check clear-result install mesh-versions result settings",
		"voip":        "account mode server services status voice",
		"vpn":         "config connect disconnect set",
		"web":         "change-password developer-login finish-quick-settings info language privacy-flag quick-settings-flag set-language set-privacy-flag",
		"wlan":        "ap auto-channel beamforming country coverage dfs guest guest-left-time ifaces initial-setup keys mac-filter mesh-agents mesh-deploy mesh-history mesh-remove nfc optimize-channel radio scan scan-results section set-mbb sta-connect sta-disconnect status switch wifi-move wifi-move-status wps wps-start",
		"sms":         "capacity delete list mark-read send settings",
	}
	if got := len(NewGroupCommands()); got != len(wanted) {
		t.Fatalf("got %d groups, want %d", got, len(wanted))
	}
	for name, actions := range wanted {
		group, rest, err := rootCmd.Find([]string{name})
		if err != nil || len(rest) != 0 || group.Name() != name {
			t.Fatalf("group %q missing from root: %v", name, err)
		}
		var names []string
		for _, action := range group.Commands() {
			names = append(names, action.Name())
			if !action.Runnable() {
				t.Errorf("%s has no action", action.CommandPath())
			}
			for _, flag := range []string{"router-type", "router-url", "router-password"} {
				if action.InheritedFlags().Lookup(flag) == nil {
					t.Errorf("%s missing %s", action.CommandPath(), flag)
				}
			}
		}
		if got := strings.Join(names, " "); got != actions {
			t.Errorf("%s: got %q, want %q", name, got, actions)
		}
	}
}

func TestGroupConnectionFlags(t *testing.T) {
	t.Setenv("ZTE_TYPE", "mf289f")
	t.Setenv("ZTE_URL", "http://env.invalid")
	t.Setenv("ZTE_PASSWORD", "env-secret")
	for _, tc := range []struct{ group, action, option, value string }{
		{"data", "stats", "type", "2"},
		{"wlan", "ap", "password", "wifi-only"},
		{"system", "tr069", "url", "https://acs.invalid"},
	} {
		t.Run(tc.group, func(t *testing.T) {
			root := &cobra.Command{Use: "test"}
			root.AddCommand(NewGroupCommands()...)
			action, _, err := root.Find([]string{tc.group, tc.action})
			if err != nil {
				t.Fatal(err)
			}
			if err := action.ParseFlags([]string{"--" + tc.option, tc.value}); err != nil {
				t.Fatal(err)
			}
			if groupRouterType(action) != "mf289f" || groupSetting(action, "router-url", "ZTE_URL") != "http://env.invalid" || groupSetting(action, "router-password", "ZTE_PASSWORD") != "env-secret" {
				t.Fatal("action flag overrode router defaults")
			}
			if err := action.ParseFlags([]string{"-t", "g5ts", "--router-url", "http://cli.invalid", "-p", "cli-secret"}); err != nil {
				t.Fatal(err)
			}
			if groupRouterType(action) != "g5ts" || groupSetting(action, "router-url", "ZTE_URL") != "http://cli.invalid" || groupSetting(action, "router-password", "ZTE_PASSWORD") != "cli-secret" {
				t.Fatal("router flags did not override environment")
			}
			if action.Flag(tc.option).Value.String() != tc.value {
				t.Fatal("router flag overwrote action parameter")
			}
		})
	}
}

func TestBandAndTrafficParsers(t *testing.T) {
	for _, input := range []string{"28", "n28", "band28", "28,"} {
		bands, err := groupParseBands(input, g5ts.LTEBands[:])
		if err != nil {
			t.Errorf("parse %q: %v", input, err)
			continue
		}
		if len(bands) != 1 || bands[0] != 28 {
			t.Errorf("parse %q = %v", input, bands)
		}
	}
	if _, err := groupTrafficLimitType(""); err == nil {
		t.Fatal("empty limit type accepted")
	}
	if _, err := groupTrafficLimitType("data"); err != nil {
		t.Fatal(err)
	}
}
