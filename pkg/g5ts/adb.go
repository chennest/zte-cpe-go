package g5ts

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

const (
	adbPort  = uint16(5555)
	adbNVKey = "persist.adb.tcp.port"
)

// ADBStatus describes persistent adbd exposure. A nil Port means the firmware's
// loopback default; Listening means adbd listens on all interfaces at TCP 5555.
type ADBStatus struct {
	Port      *uint16 `json:"port"`
	Listening bool    `json:"listening"`
}

// EnableADB exposes the stock unauthenticated root adbd on all interfaces and
// persists persist.adb.tcp.port=5555 across reboots with nv save. It invokes the
// privileged Shell transport and verifies the resulting state. Nothing enables
// ADB unless this method is called explicitly.
func (c *G5tsClient) EnableADB(ctx context.Context) error {
	if _, err := c.Shell(ctx, adbSetCommand(adbNVKey+"=5555")); err != nil {
		return err
	}
	status, err := c.ADBStatus(ctx)
	if err != nil {
		return err
	}
	if status.Port == nil || *status.Port != adbPort || !status.Listening {
		return fmt.Errorf("adb enable did not take effect: %+v", status)
	}
	return nil
}

// DisableADB clears the persistent NV key, saves that change, restarts adbd and
// verifies restoration of the loopback-only default. It also invokes Shell.
func (c *G5tsClient) DisableADB(ctx context.Context) error {
	if _, err := c.Shell(ctx, adbSetCommand(adbNVKey+"=")); err != nil {
		return err
	}
	status, err := c.ADBStatus(ctx)
	if err != nil {
		return err
	}
	if status.Port != nil || status.Listening {
		return fmt.Errorf("adb disable did not take effect: %+v", status)
	}
	return nil
}

// ADBStatus reads the persistent NV setting and checks the wildcard TCP listener.
// Unlike EnableADB and DisableADB, this is read-only on NV but still needs Shell.
func (c *G5tsClient) ADBStatus(ctx context.Context) (ADBStatus, error) {
	output, err := c.Shell(ctx, fmt.Sprintf("echo PORT=$(nv get %s); netstat -ltn 2>/dev/null | grep -q '0.0.0.0:%d ' && echo LISTEN=1 || echo LISTEN=0", adbNVKey, adbPort))
	if err != nil {
		return ADBStatus{}, err
	}
	return parseADBStatus(output)
}

func adbSetCommand(assignment string) string {
	return fmt.Sprintf("nv set %s; nv save; /etc/init.d/adbd restart; sleep 2", assignment)
}

func parseADBStatus(output string) (ADBStatus, error) {
	var status ADBStatus
	for _, line := range rustLines(output) {
		if value, ok := strings.CutPrefix(line, "PORT="); ok {
			value = strings.TrimSpace(value)
			if value == "" {
				status.Port = nil
				continue
			}
			parsed, err := strconv.ParseUint(value, 10, 16)
			if err != nil {
				return ADBStatus{}, fmt.Errorf("parse ADB port %q: %w", value, err)
			}
			port := uint16(parsed)
			status.Port = &port
		} else if value, ok := strings.CutPrefix(line, "LISTEN="); ok {
			status.Listening = strings.TrimSpace(value) == "1"
		}
	}
	return status, nil
}
