package g5ts

import (
	"context"
	"fmt"
)

// QoSSettings contains the fields simulated by the G5TS web UI. Some firmware
// returns no QoS data; the zero value represents that response.
type QoSSettings struct {
	UploadTotalLimitRate   *string        `json:"upload_total_limit_rate"`
	UploadTotalLimitUnit   *string        `json:"upload_total_limit_unit"`
	DownloadTotalLimitRate *string        `json:"download_total_limit_rate"`
	DownloadTotalLimitUnit *string        `json:"download_total_limit_unit"`
	QoSSmartSwitch         *string        `json:"qos_smart_switch"`
	QoSSmartPriorityType   *string        `json:"qos_smart_pri_type"`
	Extra                  map[string]any `json:"-"`
}

func (v *QoSSettings) UnmarshalJSON(data []byte) error {
	type plain QoSSettings
	var decoded plain
	extra, err := flqdUnmarshalObject(data, &decoded, flqdStringFieldKinds(
		"upload_total_limit_rate", "upload_total_limit_unit", "download_total_limit_rate",
		"download_total_limit_unit", "qos_smart_switch", "qos_smart_pri_type"))
	if err != nil {
		return err
	}
	*v = QoSSettings(decoded)
	v.Extra = extra
	return nil
}

func (v QoSSettings) MarshalJSON() ([]byte, error) {
	type plain QoSSettings
	return flqdMarshalObject(plain(v), v.Extra)
}

type RouterGetQoSCommand struct{}

func (c *RouterGetQoSCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterGetQoSCommand) Method() string      { return "router_get_qos" }
func (c *RouterGetQoSCommand) Authenticated() bool { return true }

// RouterSetQoSCommand forwards only non-nil fields, just like the web UI.
type RouterSetQoSCommand struct {
	UploadTotalLimitRate   *string `json:"upload_total_limit_rate,omitempty"`
	UploadTotalLimitUnit   *string `json:"upload_total_limit_unit,omitempty"`
	DownloadTotalLimitRate *string `json:"download_total_limit_rate,omitempty"`
	DownloadTotalLimitUnit *string `json:"download_total_limit_unit,omitempty"`
	QoSSmartSwitch         *string `json:"qos_smart_switch,omitempty"`
	QoSSmartPriorityType   *string `json:"qos_smart_pri_type,omitempty"`
}

func (c *RouterSetQoSCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetQoSCommand) Method() string      { return "router_set_qos" }
func (c *RouterSetQoSCommand) Authenticated() bool { return true }

func (c *G5tsClient) QoSSettings(ctx context.Context) (QoSSettings, error) {
	var result QoSSettings
	command := &RouterGetQoSCommand{}
	if err := c.call(ctx, command.Module(), command.Method(), command, &result); err != nil {
		return result, fmt.Errorf("failed to get QoS settings: %w", err)
	}
	return result, nil
}

// QoSSetSettings sends only the non-nil fields in settings.
func (c *G5tsClient) QoSSetSettings(ctx context.Context, settings *QoSSettings) error {
	command := &RouterSetQoSCommand{
		UploadTotalLimitRate: settings.UploadTotalLimitRate, UploadTotalLimitUnit: settings.UploadTotalLimitUnit,
		DownloadTotalLimitRate: settings.DownloadTotalLimitRate, DownloadTotalLimitUnit: settings.DownloadTotalLimitUnit,
		QoSSmartSwitch: settings.QoSSmartSwitch, QoSSmartPriorityType: settings.QoSSmartPriorityType,
	}
	if _, err := c.sendCommand(ctx, command); err != nil {
		return fmt.Errorf("failed to set QoS settings: %w", err)
	}
	return nil
}
