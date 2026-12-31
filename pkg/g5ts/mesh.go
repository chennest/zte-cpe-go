package g5ts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type NightModeState struct {
	Enabled     *bool                      `json:"switch"`
	StartTime   *string                    `json:"starttime"`
	EndTime     *string                    `json:"endtime"`
	IsNightMode *bool                      `json:"is_nightmode"`
	Extra       map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *NightModeState) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v NightModeState) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type LEDMeshSettings struct {
	MeshCount    *int64                     `json:"mesh_count"`
	MeshInfoList []MeshNodeNightMode        `json:"mesh_info_list"`
	Extra        map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *LEDMeshSettings) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v LEDMeshSettings) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type MeshNodeNightMode struct {
	MACAddress         *string                    `json:"mac_address"`
	NightModeSwitch    *bool                      `json:"nightmode_switch"`
	NightModeStartTime *string                    `json:"nightmode_start_time"`
	NightModeEndTime   *string                    `json:"nightmode_end_time"`
	DeviceName         *string                    `json:"device_name"`
	Extra              map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *MeshNodeNightMode) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v MeshNodeNightMode) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type MeshNodeType string

const (
	MeshNodeTypeCAP MeshNodeType = "cap"
	MeshNodeTypeRE  MeshNodeType = "re"
)

func (t MeshNodeType) String() string { return string(t) }

type MeshNodeNightModeSettings struct {
	NodeType   MeshNodeType `json:"node_type"`
	MACAddress string       `json:"mac_address"`
	Enabled    bool         `json:"enabled"`
	Start      string       `json:"start"`
	End        string       `json:"end"`
	DeviceName string       `json:"device_name"`
}

// NormalizeHHMM normalizes H:MM/HH:MM exactly like the router web UI.
func NormalizeHHMM(value string) (string, error) {
	hourText, minuteText, ok := strings.Cut(value, ":")
	if !ok {
		return "", fmt.Errorf("invalid time %q, expected HH:MM", value)
	}
	hour, err := strconv.ParseUint(strings.TrimSpace(hourText), 10, 32)
	if err != nil {
		return "", fmt.Errorf("invalid hour in %q: %w", value, err)
	}
	minute, err := strconv.ParseUint(strings.TrimSpace(minuteText), 10, 32)
	if err != nil {
		return "", fmt.Errorf("invalid minute in %q: %w", value, err)
	}
	if hour > 23 || minute > 59 {
		return "", fmt.Errorf("invalid time %q, expected HH:MM", value)
	}
	return fmt.Sprintf("%02d:%02d", hour, minute), nil
}
func meshAgentInfo(settings MeshNodeNightModeSettings) (string, error) {
	if strings.ContainsAny(settings.MACAddress, ",;") || strings.ContainsAny(settings.DeviceName, ",;") {
		return "", errors.New("MAC address and device name must not contain ',' or ';'")
	}
	start, err := NormalizeHHMM(settings.Start)
	if err != nil {
		return "", err
	}
	end, err := NormalizeHHMM(settings.End)
	if err != nil {
		return "", err
	}
	enabled := "0"
	if settings.Enabled {
		enabled = "1"
	}
	return fmt.Sprintf("%s,%s,%s,%s,%s,%s;", settings.NodeType, settings.MACAddress, enabled, start, end, settings.DeviceName), nil
}
func (c *G5tsClient) MeshRebootNode(ctx context.Context, mac string) error {
	if err := callPortCommand(ctx, c, &MeshRebootCommand{TargetAddr: mac}, nil); err != nil {
		return fmt.Errorf("failed to reboot mesh node: %w", err)
	}
	return nil
}
func (c *G5tsClient) MeshRemoveNode(ctx context.Context, mac string) error {
	if err := callPortCommand(ctx, c, &MeshResetCommand{TargetAddr: mac}, nil); err != nil {
		return fmt.Errorf("failed to remove mesh node: %w", err)
	}
	return nil
}
func (c *G5tsClient) NightMode(ctx context.Context) (NightModeState, error) {
	var out NightModeState
	if err := callPortCommand(ctx, c, &GetNightModeStateCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get night mode state: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) SetNightMode(ctx context.Context, enabled bool, start, end *string) error {
	command := &SetNightModeStateCommand{Enabled: enabled}
	if enabled {
		if start == nil {
			return errors.New("start time required to enable night mode")
		}
		if end == nil {
			return errors.New("end time required to enable night mode")
		}
		startTime, err := NormalizeHHMM(*start)
		if err != nil {
			return err
		}
		endTime, err := NormalizeHHMM(*end)
		if err != nil {
			return err
		}
		command.StartTime, command.EndTime = portPtr(startTime), portPtr(endTime)
	}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to set night mode: %w", err)
	}
	return nil
}
func (c *G5tsClient) LEDMeshSettings(ctx context.Context) (LEDMeshSettings, error) {
	var out LEDMeshSettings
	if err := callPortCommand(ctx, c, &GetLEDMeshSettingsCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get mesh LED settings: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) SetMeshNodeNightMode(ctx context.Context, settings MeshNodeNightModeSettings) error {
	info, err := meshAgentInfo(settings)
	if err != nil {
		return err
	}
	if err := callPortCommand(ctx, c, &LEDMeshChangeAgentNightModeCommand{AgentInfo: info}, nil); err != nil {
		return fmt.Errorf("failed to set mesh node night mode: %w", err)
	}
	return nil
}
