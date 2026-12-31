package g5ts

// DevicePowerOffCommand powers off the router. RebootCommand in commands.go
// provides the corresponding device_reboot command.
type DevicePowerOffCommand struct {
	ModuleName string `json:"moduleName"`
}

func NewDevicePowerOffCommand() *DevicePowerOffCommand {
	return &DevicePowerOffCommand{ModuleName: "web"}
}
func (*DevicePowerOffCommand) Module() string      { return "zwrt_mc.device.manager" }
func (*DevicePowerOffCommand) Method() string      { return "device_poweroff" }
func (*DevicePowerOffCommand) Authenticated() bool { return true }

// DeviceResetCommand restores factory defaults.
type DeviceResetCommand struct {
	ModuleName string `json:"moduleName"`
	ResetFlag  int    `json:"resetFlag"`
}

func NewDeviceResetCommand() *DeviceResetCommand {
	return &DeviceResetCommand{ModuleName: "web"}
}
func (*DeviceResetCommand) Module() string      { return "zwrt_mc.device.manager" }
func (*DeviceResetCommand) Method() string      { return "device_reset" }
func (*DeviceResetCommand) Authenticated() bool { return true }

// DeviceBackupProcCommand prepares a backup downloadable at backup/back_parameter.
type DeviceBackupProcCommand struct {
	ProcType string `json:"procType"`
}

func NewDeviceBackupProcCommand() *DeviceBackupProcCommand {
	return &DeviceBackupProcCommand{ProcType: "web"}
}
func (*DeviceBackupProcCommand) Module() string      { return "zwrt_mc.device.manager" }
func (*DeviceBackupProcCommand) Method() string      { return "device_backup_proc" }
func (*DeviceBackupProcCommand) Authenticated() bool { return true }

// DeviceRestoreProcCommand applies an already uploaded backup.
type DeviceRestoreProcCommand struct {
	ProcType string `json:"procType"`
}

func NewDeviceRestoreProcCommand() *DeviceRestoreProcCommand {
	return &DeviceRestoreProcCommand{ProcType: "web"}
}
func (*DeviceRestoreProcCommand) Module() string      { return "zwrt_mc.device.manager" }
func (*DeviceRestoreProcCommand) Method() string      { return "device_restore_proc" }
func (*DeviceRestoreProcCommand) Authenticated() bool { return true }

// DeviceManagerGetInfoCommand reads the requested deviceInfoList keys.
type DeviceManagerGetInfoCommand struct {
	DeviceInfoList []string `json:"deviceInfoList"`
}

func (*DeviceManagerGetInfoCommand) Module() string      { return "zwrt_mc.device.manager" }
func (*DeviceManagerGetInfoCommand) Method() string      { return "get_device_info" }
func (*DeviceManagerGetInfoCommand) Authenticated() bool { return true }

// DeviceManagerSetInfoCommand writes deviceInfoList values.
type DeviceManagerSetInfoCommand struct {
	DeviceInfoList map[string]any `json:"deviceInfoList"`
}

func (*DeviceManagerSetInfoCommand) Module() string      { return "zwrt_mc.device.manager" }
func (*DeviceManagerSetInfoCommand) Method() string      { return "set_device_info" }
func (*DeviceManagerSetInfoCommand) Authenticated() bool { return true }
