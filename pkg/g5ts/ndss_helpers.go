package g5ts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// ndssUnmarshal decodes the firmware's loosely typed JSON into a struct.
// Scalar values may be JSON strings, numbers or booleans. Invalid optional
// scalars are left nil, matching the Rust opt_* deserializers. A field named
// Extra receives every otherwise unknown property as raw JSON.
func ndssUnmarshal(data []byte, dst any) error {
	var properties map[string]json.RawMessage
	if err := json.Unmarshal(data, &properties); err != nil {
		return err
	}

	value := reflect.ValueOf(dst)
	if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("ndssUnmarshal destination must be a non-nil struct pointer")
	}
	value = value.Elem()
	typ := value.Type()
	known := make(map[string]struct{}, value.NumField())

	for i := 0; i < value.NumField(); i++ {
		fieldInfo := typ.Field(i)
		field := value.Field(i)
		if fieldInfo.PkgPath != "" || !field.CanSet() {
			continue
		}
		name := strings.Split(fieldInfo.Tag.Get("json"), ",")[0]
		if name == "-" {
			continue
		}
		if name == "" {
			name = fieldInfo.Name
		}
		known[name] = struct{}{}
		raw, ok := properties[name]
		if !ok {
			continue
		}
		if err := ndssSetJSONValue(field, raw); err != nil {
			return fmt.Errorf("decode field %s: %w", name, err)
		}
	}

	if extra := value.FieldByName("Extra"); extra.IsValid() && extra.CanSet() &&
		extra.Type() == reflect.TypeOf(map[string]json.RawMessage{}) {
		values := make(map[string]json.RawMessage)
		for name, raw := range properties {
			if _, ok := known[name]; !ok {
				values[name] = raw
			}
		}
		extra.Set(reflect.ValueOf(values))
	}
	return nil
}

func ndssSetJSONValue(field reflect.Value, raw json.RawMessage) error {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		field.SetZero()
		return nil
	}

	value := field
	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}
		value = field.Elem()
	}

	switch value.Kind() {
	case reflect.String:
		text, ok := ndssJSONString(raw)
		if !ok {
			field.SetZero()
			return nil
		}
		value.SetString(text)
		return nil
	case reflect.Bool:
		var decoded any
		if err := ndssDecodeScalar(raw, &decoded); err != nil {
			field.SetZero()
			return nil
		}
		parsed, ok := boolValue(decoded)
		if !ok {
			field.SetZero()
			return nil
		}
		value.SetBool(parsed)
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		parsed, ok := ndssJSONInt64(raw)
		if !ok || value.OverflowInt(parsed) {
			field.SetZero()
			return nil
		}
		value.SetInt(parsed)
		return nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		parsed, ok := ndssJSONInt64(raw)
		if !ok || parsed < 0 || value.OverflowUint(uint64(parsed)) {
			field.SetZero()
			return nil
		}
		value.SetUint(uint64(parsed))
		return nil
	case reflect.Float32, reflect.Float64:
		parsed, ok := ndssJSONFloat64(raw)
		if !ok || value.OverflowFloat(parsed) {
			field.SetZero()
			return nil
		}
		value.SetFloat(parsed)
		return nil
	default:
		return json.Unmarshal(raw, value.Addr().Interface())
	}
}

func ndssDecodeScalar(raw json.RawMessage, out *any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	return decoder.Decode(out)
}

func ndssJSONString(raw json.RawMessage) (string, bool) {
	var decoded any
	if err := ndssDecodeScalar(raw, &decoded); err != nil || decoded == nil {
		return "", false
	}
	switch decoded.(type) {
	case string, json.Number, float64, bool:
		return stringValue(decoded), true
	default:
		// serde's opt_string serializes arrays and objects back to JSON.
		return string(raw), true
	}
}

func ndssJSONInt64(raw json.RawMessage) (int64, bool) {
	var decoded any
	if err := ndssDecodeScalar(raw, &decoded); err != nil {
		return 0, false
	}
	if number, ok := decoded.(json.Number); ok {
		if parsed, err := number.Int64(); err == nil {
			return parsed, true
		}
		// serde accepts a JSON floating point number by truncating it, but a
		// floating point string is not accepted by the integer parser.
		if parsed, err := number.Float64(); err == nil {
			return int64(parsed), true
		}
		return 0, false
	}
	return intValue(decoded)
}

func ndssJSONFloat64(raw json.RawMessage) (float64, bool) {
	var decoded any
	if err := ndssDecodeScalar(raw, &decoded); err != nil {
		return 0, false
	}
	switch value := decoded.(type) {
	case json.Number:
		parsed, err := value.Float64()
		return parsed, err == nil
	case float64:
		return value, true
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func ndssUCISection(ctx context.Context, c *G5tsClient, config, section string, out any) error {
	raw, err := c.uciGet(ctx, config, strPtr(section))
	if err != nil {
		return err
	}
	var response struct {
		Values json.RawMessage `json:"values"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return fmt.Errorf("unexpected UCI response: %w", err)
	}
	if len(response.Values) == 0 {
		return fmt.Errorf("unexpected UCI response: values missing")
	}
	if err := json.Unmarshal(response.Values, out); err != nil {
		return fmt.Errorf("unexpected UCI values: %w", err)
	}
	return nil
}

func ndssSleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func ndssPtr[T any](value T) *T {
	return &value
}

func ndssZeroOne(value bool) int {
	if value {
		return 1
	}
	return 0
}
