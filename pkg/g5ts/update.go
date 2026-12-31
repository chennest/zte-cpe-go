package g5ts

import (
	"context"
	"fmt"
	"strings"
)

// UpdateResult is returned by zwrt_fota_res.api.get_update_result.
type UpdateResult struct {
	Result    *int64         `json:"result"`
	ErrorCode *int64         `json:"errorcode"`
	Reserved  *string        `json:"reserved"`
	Extra     map[string]any `json:"-"`
}

// DMUpdateConfig is UCI zwrt_zte_dm.dm_update.
type DMUpdateConfig struct {
	DMUpdateMode             *bool          `json:"dm_update_mode"`
	DMUpdateRoamPermission   *bool          `json:"dm_update_roam_permission"`
	DMUpdateSuccessfulTime   *string        `json:"dm_update_successful_time"`
	MasterDeviceInformation  *string        `json:"master_device_information"`
	SlaverDeviceInformation1 *string        `json:"slaver_device_information_1"`
	SlaverDeviceInformation2 *string        `json:"slaver_device_information_2"`
	SlaverDeviceInformation3 *string        `json:"slaver_device_information_3"`
	SlaverDeviceInformation4 *string        `json:"slaver_device_information_4"`
	Extra                    map[string]any `json:"-"`
}

// MeshNodeVersion is one parsed firmware entry for a mesh node.
type MeshNodeVersion struct {
	NodeType       string  `json:"node_type"`
	MACAddress     string  `json:"mac_address"`
	DeviceName     string  `json:"device_name"`
	CurrentVersion string  `json:"current_version"`
	NewVersion     *string `json:"new_version"`
	Status         *string `json:"status"`
}

// MeshNodes parses master and slaver device information, skipping empty or
// malformed entries with fewer than four comma-separated fields.
func (c DMUpdateConfig) MeshNodes() []MeshNodeVersion {
	var nodes []MeshNodeVersion
	for _, info := range []*string{
		c.MasterDeviceInformation, c.SlaverDeviceInformation1, c.SlaverDeviceInformation2,
		c.SlaverDeviceInformation3, c.SlaverDeviceInformation4,
	} {
		if info == nil {
			continue
		}
		if node, ok := parseMeshNodeVersion(*info); ok {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func parseMeshNodeVersion(value string) (MeshNodeVersion, bool) {
	parts := strings.Split(value, ",")
	if len(parts) < 4 {
		return MeshNodeVersion{}, false
	}
	node := MeshNodeVersion{
		NodeType: parts[0], MACAddress: parts[1], DeviceName: parts[2], CurrentVersion: parts[3],
	}
	if len(parts) > 4 {
		text := strings.TrimSpace(parts[4])
		node.NewVersion = &text
	}
	if len(parts) > 5 {
		text := strings.TrimSpace(parts[5])
		node.Status = &text
	}
	return node, true
}

func (r *UpdateResult) UnmarshalJSON(data []byte) error { return maintenanceDecodeJSON(data, r) }
func (r UpdateResult) MarshalJSON() ([]byte, error)     { return maintenanceEncodeJSON(r) }
func (c *DMUpdateConfig) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, c)
}
func (c DMUpdateConfig) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(c) }

// CheckNewVersion starts a firmware update check; progress appears in router status.
func (c *G5tsClient) CheckNewVersion(ctx context.Context) error {
	return c.maintenanceSend(ctx, &DMCheckNewVersionCommand{}, "failed to start update check")
}

// CheckNewVersionAllNodes starts update checks across the mesh.
func (c *G5tsClient) CheckNewVersionAllNodes(ctx context.Context) error {
	return c.maintenanceSend(ctx, &DMBroadcastCheckNewVersionCommand{}, "failed to start mesh update check")
}

// ConfirmUpdateDownload downloads and installs the offered firmware.
func (c *G5tsClient) ConfirmUpdateDownload(ctx context.Context) error {
	return c.maintenanceSend(ctx, &DMConfirmDownloadCommand{}, "failed to confirm update download")
}

// ConfirmUpdateDownloadAllNodes updates every mesh node.
func (c *G5tsClient) ConfirmUpdateDownloadAllNodes(ctx context.Context) error {
	return c.maintenanceSend(ctx, &DMBroadcastConfirmDownloadCommand{}, "failed to confirm mesh update download")
}

// CancelUpdateDownload declines or postpones the offered update.
func (c *G5tsClient) CancelUpdateDownload(ctx context.Context) error {
	return c.maintenanceSend(ctx, &DMCancelDownloadCommand{}, "failed to cancel update download")
}

// RefreshMeshVersionInfo asks mesh nodes to refresh their version information.
func (c *G5tsClient) RefreshMeshVersionInfo(ctx context.Context) error {
	return c.maintenanceSend(ctx, &DMBroadcastRefreshDeviceInfoCommand{}, "failed to refresh mesh version info")
}

// SetUpdateMode changes automatic checks and optionally roaming permission.
// A nil roaming value leaves that permission unchanged.
func (c *G5tsClient) SetUpdateMode(ctx context.Context, autoCheck bool, roaming *bool) error {
	return c.maintenanceSend(ctx, &DMSetUpdateModeCommand{
		DMUpdateMode: autoCheck, DMUpdateRoamPermission: roaming,
	}, "failed to set update mode")
}

// UpdateConfig reads FOTA and mesh update configuration.
func (c *G5tsClient) UpdateConfig(ctx context.Context) (DMUpdateConfig, error) {
	var out DMUpdateConfig
	if err := c.maintenanceUCISection(ctx, "zwrt_zte_dm", "dm_update", &out); err != nil {
		return out, fmt.Errorf("failed to read update settings: %w", err)
	}
	return out, nil
}

// UpdateResult reads the result of the last update.
func (c *G5tsClient) UpdateResult(ctx context.Context) (UpdateResult, error) {
	var out UpdateResult
	if err := c.maintenanceCall(ctx, NewGetUpdateResultCommand(), &out); err != nil {
		return out, fmt.Errorf("failed to get update result: %w", err)
	}
	return out, nil
}

// ClearUpdateResult clears the last update result.
func (c *G5tsClient) ClearUpdateResult(ctx context.Context) error {
	return c.maintenanceSend(ctx, NewClearUpdateResultCommand(), "failed to clear update result")
}
