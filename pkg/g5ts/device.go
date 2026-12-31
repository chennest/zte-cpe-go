package g5ts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"reflect"
	"strconv"
	"strings"
)

const (
	deviceConfigBackupPath = "backup/back_parameter"
	deviceConfigUploadPath = "cgi-bin/cgi-upload"
	deviceUploadField      = "filename"
)

// VersionInfo is UCI zwrt_common_info.common_config.
type VersionInfo struct {
	WAInnerVersion  *string        `json:"wa_inner_version"`
	HardwareVersion *string        `json:"hardware_version"`
	WebREDVersion   *string        `json:"web_red_version"`
	Extra           map[string]any `json:"-"`
}

// PowerSettings is UCI zwrt_zte_mc.power.
type PowerSettings struct {
	QuickenPowerOn *bool          `json:"quicken_power_on"`
	Extra          map[string]any `json:"-"`
}

// RebootSchedule is UCI zwrt_zte_mc.reboot_schedule. Mode 1 is weekly and
// mode 2 reboots every RebootDOD days.
type RebootSchedule struct {
	RebootScheduleEnable  *bool  `json:"reboot_schedule_enable"`
	RebootScheduleMode    *int64 `json:"reboot_schedule_mode"`
	RebootDOW             *int64 `json:"reboot_dow"`
	RebootHour1           *int64 `json:"reboot_hour1"`
	RebootMin1            *int64 `json:"reboot_min1"`
	RebootTimeframeHours1 *int64 `json:"reboot_timeframe_hours1"`
	RebootDOD             *int64 `json:"reboot_dod"`
	RebootHour2           *int64 `json:"reboot_hour2"`
	RebootMin2            *int64 `json:"reboot_min2"`
	RebootTimeframeHours2 *int64 `json:"reboot_timeframe_hours2"`
}

// DeviceInfoList returns the all-string values expected by set_device_info.
func (s RebootSchedule) DeviceInfoList() map[string]any {
	out := make(map[string]any)
	if s.RebootScheduleEnable != nil {
		out["reboot_schedule_enable"] = deviceBoolString(*s.RebootScheduleEnable)
	}
	for key, value := range map[string]*int64{
		"reboot_schedule_mode": s.RebootScheduleMode,
		"reboot_hour1":         s.RebootHour1, "reboot_min1": s.RebootMin1,
		"reboot_hour2": s.RebootHour2, "reboot_min2": s.RebootMin2,
		"reboot_timeframe_hours1": s.RebootTimeframeHours1,
		"reboot_timeframe_hours2": s.RebootTimeframeHours2,
		"reboot_dow":              s.RebootDOW, "reboot_dod": s.RebootDOD,
	} {
		if value != nil {
			out[key] = strconv.FormatInt(*value, 10)
		}
	}
	return out
}

func (s RebootSchedule) validate() error {
	valid := func(value *int64, low, high int64) bool {
		return value == nil || *value >= low && *value <= high
	}
	if !valid(s.RebootScheduleMode, 1, 2) || !valid(s.RebootDOW, 0, 6) ||
		!valid(s.RebootDOD, 1, 30) || !valid(s.RebootHour1, 0, 23) ||
		!valid(s.RebootHour2, 0, 23) || !valid(s.RebootMin1, 0, 59) ||
		!valid(s.RebootMin2, 0, 59) || !valid(s.RebootTimeframeHours1, 0, 22) ||
		!valid(s.RebootTimeframeHours2, 0, 22) {
		return fmt.Errorf("reboot schedule value out of range")
	}
	return nil
}

// HighTempStatus describes thermal data-rate throttling.
type HighTempStatus struct {
	HighTempDataLimitStatus *string        `json:"hightemp_datalimit_status"`
	Extra                   map[string]any `json:"-"`
}

// Level returns 0 for normal operation, or throttling level 2 or 3.
func (s HighTempStatus) Level() uint8 {
	if s.HighTempDataLimitStatus == nil {
		return 0
	}
	switch *s.HighTempDataLimitStatus {
	case "1":
		return 2
	case "2":
		return 3
	default:
		return 0
	}
}

func (v *VersionInfo) UnmarshalJSON(data []byte) error { return maintenanceDecodeJSON(data, v) }
func (v VersionInfo) MarshalJSON() ([]byte, error)     { return maintenanceEncodeJSON(v) }
func (p *PowerSettings) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, p)
}
func (p PowerSettings) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(p) }
func (h *HighTempStatus) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, h)
}
func (h HighTempStatus) MarshalJSON() ([]byte, error) { return maintenanceEncodeJSON(h) }
func (s *RebootSchedule) UnmarshalJSON(data []byte) error {
	return maintenanceDecodeJSON(data, s)
}

// VersionInfo reads firmware, hardware and web UI build versions.
func (c *G5tsClient) VersionInfo(ctx context.Context) (VersionInfo, error) {
	var out VersionInfo
	if err := c.maintenanceUCISection(ctx, "zwrt_common_info", "common_config", &out); err != nil {
		return out, fmt.Errorf("failed to get version info: %w", err)
	}
	return out, nil
}

// PowerOff powers the router off.
func (c *G5tsClient) PowerOff(ctx context.Context) error {
	return c.maintenanceSend(ctx, NewDevicePowerOffCommand(), "failed to power off")
}

// RebootDevice reboots the router.
func (c *G5tsClient) RebootDevice(ctx context.Context) error {
	return c.maintenanceSend(ctx, NewRebootCommand(), "failed to reboot")
}

// FactoryReset restores factory defaults and reboots the router.
func (c *G5tsClient) FactoryReset(ctx context.Context) error {
	return c.maintenanceSend(ctx, NewDeviceResetCommand(), "failed to reset to factory defaults")
}

// DeviceManagerInfo reads arbitrary device manager keys.
func (c *G5tsClient) DeviceManagerInfo(ctx context.Context, keys []string) (map[string]any, error) {
	var out map[string]any
	if keys == nil {
		keys = []string{}
	}
	if err := c.call(ctx, "zwrt_mc.device.manager", "get_device_info", &DeviceManagerGetInfoCommand{DeviceInfoList: keys}, &out); err != nil {
		return nil, fmt.Errorf("failed to get device info: %w", err)
	}
	return out, nil
}

// SetDeviceManagerInfo writes arbitrary device manager values.
func (c *G5tsClient) SetDeviceManagerInfo(ctx context.Context, values map[string]any) error {
	if values == nil {
		values = map[string]any{}
	}
	return c.maintenanceSend(ctx, &DeviceManagerSetInfoCommand{DeviceInfoList: values}, "failed to set device info")
}

// HighTempStatus reads the current thermal throttling state.
func (c *G5tsClient) HighTempStatus(ctx context.Context) (HighTempStatus, error) {
	var out HighTempStatus
	command := &DeviceManagerGetInfoCommand{DeviceInfoList: []string{"hightemp_datalimit_status"}}
	if err := c.maintenanceCall(ctx, command, &out); err != nil {
		return out, fmt.Errorf("failed to get temperature status: %w", err)
	}
	return out, nil
}

// PowerSettings reads fast-boot settings.
func (c *G5tsClient) PowerSettings(ctx context.Context) (PowerSettings, error) {
	var out PowerSettings
	if err := c.maintenanceUCISection(ctx, "zwrt_zte_mc", "power", &out); err != nil {
		return out, fmt.Errorf("failed to get power settings: %w", err)
	}
	return out, nil
}

// SetFastBoot enables or disables fast boot.
func (c *G5tsClient) SetFastBoot(ctx context.Context, enabled bool) error {
	return c.SetDeviceManagerInfo(ctx, map[string]any{"quicken_power_on": deviceBoolString(enabled)})
}

// RebootSchedule reads the scheduled reboot configuration.
func (c *G5tsClient) RebootSchedule(ctx context.Context) (RebootSchedule, error) {
	var out RebootSchedule
	if err := c.maintenanceUCISection(ctx, "zwrt_zte_mc", "reboot_schedule", &out); err != nil {
		return out, fmt.Errorf("failed to get reboot schedule: %w", err)
	}
	return out, nil
}

// SetRebootSchedule writes a scheduled reboot configuration. Enabling it in
// the web UI requires the router clock to be synchronized.
func (c *G5tsClient) SetRebootSchedule(ctx context.Context, schedule RebootSchedule) error {
	if err := schedule.validate(); err != nil {
		return err
	}
	return c.SetDeviceManagerInfo(ctx, schedule.DeviceInfoList())
}

// PrepareConfigBackup asks the router to create its downloadable backup.
func (c *G5tsClient) PrepareConfigBackup(ctx context.Context) error {
	return c.maintenanceSend(ctx, NewDeviceBackupProcCommand(), "failed to prepare configuration backup")
}

// DownloadConfigBackup prepares and downloads a configuration backup.
func (c *G5tsClient) DownloadConfigBackup(ctx context.Context) ([]byte, error) {
	if err := c.PrepareConfigBackup(ctx); err != nil {
		return nil, err
	}
	data, err := c.deviceHTTPFile(ctx, http.MethodGet, deviceConfigBackupPath, nil, "")
	if err != nil {
		return nil, fmt.Errorf("failed to download configuration backup: %w", err)
	}
	return data, nil
}

// ApplyConfigRestore applies an already uploaded backup and reboots the router.
func (c *G5tsClient) ApplyConfigRestore(ctx context.Context) error {
	return c.maintenanceSend(ctx, NewDeviceRestoreProcCommand(), "failed to restore configuration")
}

// RestoreConfigBackup uploads and applies a configuration backup, rebooting
// the router as the web UI does.
func (c *G5tsClient) RestoreConfigBackup(ctx context.Context, fileName string, data []byte) error {
	fileName = strings.NewReplacer("\"", "_", "\r", "_", "\n", "_").Replace(fileName)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, deviceUploadField, fileName))
	header.Set("Content-Type", "application/octet-stream")
	part, err := writer.CreatePart(header)
	if err != nil {
		return fmt.Errorf("failed to create configuration upload: %w", err)
	}
	if _, err = part.Write(data); err != nil {
		return fmt.Errorf("failed to create configuration upload: %w", err)
	}
	if err = writer.Close(); err != nil {
		return fmt.Errorf("failed to create configuration upload: %w", err)
	}
	response, err := c.deviceHTTPFile(ctx, http.MethodPost, deviceConfigUploadPath, &body, writer.FormDataContentType())
	if err != nil {
		return fmt.Errorf("failed to upload configuration backup: %w", err)
	}
	text := string(response)
	if !strings.Contains(text, "checksum") || !strings.Contains(text, "sha256sum") {
		return fmt.Errorf("router did not accept the configuration file")
	}
	return c.ApplyConfigRestore(ctx)
}

func (c *G5tsClient) maintenanceSend(ctx context.Context, command UbusCommand, action string) error {
	if err := c.maintenanceCall(ctx, command, nil); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

func (c *G5tsClient) maintenanceCall(ctx context.Context, command UbusCommand, out any) error {
	if err := c.call(ctx, command.Module(), command.Method(), command, out); err != nil {
		return err
	}
	return nil
}

func (c *G5tsClient) maintenanceUCISection(ctx context.Context, config, section string, out any) error {
	raw, err := c.uciGet(ctx, config, &section)
	if err != nil {
		return err
	}
	values := extractUCIValues(raw)
	if values == nil {
		return fmt.Errorf("missing UCI values for %s.%s", config, section)
	}
	if err := json.Unmarshal(values, out); err != nil {
		return fmt.Errorf("failed to parse UCI section %s.%s: %w", config, section, err)
	}
	return nil
}

// deviceHTTPFile performs an HTTP file transfer below the router web root.
func (c *G5tsClient) deviceHTTPFile(ctx context.Context, method, path string, body io.Reader, contentType string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.target+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Referer", c.target)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}
	return data, nil
}

func deviceBoolString(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

// maintenanceDecodeJSON decodes the scalar coercions used by these five API
// groups without relying on helpers owned by other feature ports.
func maintenanceDecodeJSON(data []byte, destination any) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	value := reflect.ValueOf(destination)
	if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("maintenance JSON destination must be a non-nil struct pointer")
	}
	value = value.Elem()
	typeInfo := value.Type()
	known := make(map[string]struct{}, typeInfo.NumField())
	for i := 0; i < typeInfo.NumField(); i++ {
		fieldInfo := typeInfo.Field(i)
		if fieldInfo.Name == "Extra" {
			field := value.Field(i)
			if field.CanSet() && field.Kind() == reflect.Map {
				field.Set(reflect.MakeMap(field.Type()))
			}
			continue
		}
		name := strings.Split(fieldInfo.Tag.Get("json"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		known[name] = struct{}{}
		field := value.Field(i)
		if field.Kind() == reflect.Slice && field.CanSet() && field.IsNil() {
			field.Set(reflect.MakeSlice(field.Type(), 0, 0))
		}
		raw, ok := fields[name]
		if !ok || string(raw) == "null" {
			continue
		}
		if err := maintenanceDecodeField(raw, value.Field(i)); err != nil {
			return fmt.Errorf("field %s: %w", name, err)
		}
	}
	for i := 0; i < typeInfo.NumField(); i++ {
		if typeInfo.Field(i).Name != "Extra" || !value.Field(i).CanSet() {
			continue
		}
		extra := value.Field(i)
		for name, raw := range fields {
			if _, ok := known[name]; ok {
				continue
			}
			var decoded any
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.UseNumber()
			if err := decoder.Decode(&decoded); err != nil {
				return fmt.Errorf("extra field %s: %w", name, err)
			}
			extra.SetMapIndex(reflect.ValueOf(name), reflect.ValueOf(decoded))
		}
	}
	return nil
}

func maintenanceDecodeField(raw json.RawMessage, destination reflect.Value) error {
	if !destination.CanSet() {
		return nil
	}
	if destination.Kind() == reflect.Pointer {
		var value any
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if err := decoder.Decode(&value); err != nil {
			return err
		}
		element := reflect.New(destination.Type().Elem())
		switch pointer := element.Interface().(type) {
		case *string:
			if value == nil {
				return nil
			}
			text, ok := value.(string)
			if !ok {
				text = maintenanceStringValue(value)
			}
			*pointer = text
		case *bool:
			parsed, ok := boolValue(value)
			if !ok {
				return nil
			}
			*pointer = parsed
		case *int64:
			parsed, ok := maintenanceInt64(value)
			if !ok {
				return nil
			}
			*pointer = parsed
		case *uint64:
			parsed, ok := maintenanceUint64(value)
			if !ok {
				return nil
			}
			*pointer = parsed
		default:
			if err := json.Unmarshal(raw, element.Interface()); err != nil {
				return err
			}
		}
		destination.Set(element)
		return nil
	}
	if destination.Kind() == reflect.Slice {
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			return err
		}
		if value == nil {
			return nil
		}
		if text, ok := value.(string); ok && text == "" {
			return nil
		}
		if _, ok := value.([]any); !ok {
			return fmt.Errorf("expected array, got %s", raw)
		}
		return json.Unmarshal(raw, destination.Addr().Interface())
	}
	return json.Unmarshal(raw, destination.Addr().Interface())
}

func maintenanceInt64(value any) (int64, bool) {
	switch number := value.(type) {
	case json.Number:
		if parsed, err := number.Int64(); err == nil {
			return parsed, true
		}
		parsed, err := strconv.ParseFloat(number.String(), 64)
		if err != nil {
			return 0, false
		}
		if parsed >= float64(math.MaxInt64) {
			return math.MaxInt64, true
		}
		if parsed <= float64(math.MinInt64) {
			return math.MinInt64, true
		}
		return int64(parsed), true
	case float64:
		return maintenanceInt64(json.Number(strconv.FormatFloat(number, 'g', -1, 64)))
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(number), 10, 64)
		return parsed, err == nil
	case bool:
		if number {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}

func maintenanceUint64(value any) (uint64, bool) {
	parsed, ok := maintenanceInt64(value)
	if !ok || parsed < 0 {
		return 0, false
	}
	return uint64(parsed), true
}

func maintenanceStringValue(value any) string {
	if text := stringValue(value); text != "" {
		return text
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func maintenanceEncodeJSON(source any) ([]byte, error) {
	value := reflect.ValueOf(source)
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil, fmt.Errorf("maintenance JSON source must be a struct")
	}
	typeInfo := value.Type()
	fields := make(map[string]any, typeInfo.NumField())
	for i := 0; i < typeInfo.NumField(); i++ {
		fieldInfo := typeInfo.Field(i)
		if fieldInfo.Name == "Extra" {
			if extra := value.Field(i); extra.Kind() == reflect.Map {
				for _, key := range extra.MapKeys() {
					fields[key.String()] = extra.MapIndex(key).Interface()
				}
			}
			continue
		}
		name := strings.Split(fieldInfo.Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			fields[name] = value.Field(i).Interface()
		}
	}
	return json.Marshal(fields)
}
