package g5ts

import "encoding/json"

// DMCheckNewVersionCommand starts a FOTA check.
type DMCheckNewVersionCommand struct{}

func (*DMCheckNewVersionCommand) Module() string      { return "zwrt_zte_dm" }
func (*DMCheckNewVersionCommand) Method() string      { return "check_new_version" }
func (*DMCheckNewVersionCommand) Authenticated() bool { return true }

// DMBroadcastCheckNewVersionCommand starts FOTA checks on all mesh nodes.
type DMBroadcastCheckNewVersionCommand struct{}

func (*DMBroadcastCheckNewVersionCommand) Module() string      { return "zwrt_zte_dm" }
func (*DMBroadcastCheckNewVersionCommand) Method() string      { return "broadcast_check_new_version" }
func (*DMBroadcastCheckNewVersionCommand) Authenticated() bool { return true }

// DMConfirmDownloadCommand confirms firmware download and installation.
type DMConfirmDownloadCommand struct{}

func (*DMConfirmDownloadCommand) Module() string      { return "zwrt_zte_dm" }
func (*DMConfirmDownloadCommand) Method() string      { return "confirm_download" }
func (*DMConfirmDownloadCommand) Authenticated() bool { return true }

// DMBroadcastConfirmDownloadCommand confirms updates on all mesh nodes.
type DMBroadcastConfirmDownloadCommand struct{}

func (*DMBroadcastConfirmDownloadCommand) Module() string      { return "zwrt_zte_dm" }
func (*DMBroadcastConfirmDownloadCommand) Method() string      { return "broadcast_confirm_download" }
func (*DMBroadcastConfirmDownloadCommand) Authenticated() bool { return true }

// DMCancelDownloadCommand cancels or postpones an offered update.
type DMCancelDownloadCommand struct{}

func (*DMCancelDownloadCommand) Module() string      { return "zwrt_zte_dm" }
func (*DMCancelDownloadCommand) Method() string      { return "cancel_download" }
func (*DMCancelDownloadCommand) Authenticated() bool { return true }

// DMBroadcastRefreshDeviceInfoCommand refreshes mesh version information.
type DMBroadcastRefreshDeviceInfoCommand struct{}

func (*DMBroadcastRefreshDeviceInfoCommand) Module() string { return "zwrt_zte_dm" }
func (*DMBroadcastRefreshDeviceInfoCommand) Method() string {
	return "broadcast_refresh_deviceinfo"
}
func (*DMBroadcastRefreshDeviceInfoCommand) Authenticated() bool { return true }

// DMSetUpdateModeCommand changes automatic update behavior.
type DMSetUpdateModeCommand struct {
	DMUpdateMode           bool  `json:"dm_update_mode"`
	DMUpdateRoamPermission *bool `json:"dm_update_roam_permission,omitempty"`
}

func (*DMSetUpdateModeCommand) Module() string      { return "zwrt_zte_dm" }
func (*DMSetUpdateModeCommand) Method() string      { return "set_update_mode" }
func (*DMSetUpdateModeCommand) Authenticated() bool { return true }
func (c DMSetUpdateModeCommand) MarshalJSON() ([]byte, error) {
	out := map[string]string{"dm_update_mode": deviceBoolString(c.DMUpdateMode)}
	if c.DMUpdateRoamPermission != nil {
		out["dm_update_roam_permission"] = deviceBoolString(*c.DMUpdateRoamPermission)
	}
	return json.Marshal(out)
}

// ClearUpdateResultCommand clears the stored FOTA result.
type ClearUpdateResultCommand struct {
	ModuleName string `json:"moduleName"`
}

func NewClearUpdateResultCommand() *ClearUpdateResultCommand {
	return &ClearUpdateResultCommand{ModuleName: "web"}
}
func (*ClearUpdateResultCommand) Module() string      { return "zwrt_upd.api" }
func (*ClearUpdateResultCommand) Method() string      { return "clear_update_result" }
func (*ClearUpdateResultCommand) Authenticated() bool { return true }

// GetUpdateResultCommand reads the stored FOTA result.
type GetUpdateResultCommand struct {
	ModuleName string `json:"moduleName"`
}

func NewGetUpdateResultCommand() *GetUpdateResultCommand {
	return &GetUpdateResultCommand{ModuleName: "web"}
}
func (*GetUpdateResultCommand) Module() string      { return "zwrt_fota_res.api" }
func (*GetUpdateResultCommand) Method() string      { return "get_update_result" }
func (*GetUpdateResultCommand) Authenticated() bool { return true }
