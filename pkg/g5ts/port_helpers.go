package g5ts

// This file contains the wire-format helpers shared by the expanded G5TS
// APIs. Router firmware deliberately mixes strings, numbers and booleans in
// otherwise identical fields; parsing is therefore more lenient than the Go
// standard library's default struct decoding.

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

const expandedRPCModuleName = "web"

func portDecodeValue(raw json.RawMessage) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

func portString(value any) (string, bool) {
	switch v := value.(type) {
	case nil:
		return "", false
	case string:
		return v, true
	case json.Number:
		return v.String(), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case bool:
		if v {
			return "1", true
		}
		return "0", true
	default:
		data, err := json.Marshal(value)
		return string(data), err == nil
	}
}

func portInt64(value any) (int64, bool) {
	switch v := value.(type) {
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n, true
		}
		f, err := v.Float64()
		return int64(f), err == nil
	case float64:
		return int64(v), true
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n, err == nil
	case bool:
		if v {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}

func portBool(value any) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case json.Number:
		n, err := v.Int64()
		return n != 0, err == nil
	case float64:
		return v != 0, true
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "on", "yes", "enable", "enabled":
			return true, true
		case "0", "false", "off", "no", "disable", "disabled":
			return false, true
		}
	}
	return false, false
}

func portFieldName(field reflect.StructField) string {
	name := strings.Split(field.Tag.Get("json"), ",")[0]
	if name == "" {
		name = field.Name
	}
	return name
}

// unmarshalPortObject decodes optional scalar fields, lenient arrays and
// serde-style flattened Extra maps. Every response model has a small
// UnmarshalJSON wrapper which delegates here.
func unmarshalPortObject(data []byte, target any) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return err
	}
	if object == nil {
		return fmt.Errorf("expected object, got null")
	}

	value := reflect.ValueOf(target)
	if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("g5ts decode target must be a non-nil struct pointer")
	}
	value = value.Elem()
	typ := value.Type()
	fields := make(map[string]int, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Tag.Get("g5ts") == "inline" || field.Tag.Get("g5ts") == "skipdecode" || !field.IsExported() {
			continue
		}
		name := portFieldName(field)
		if name != "-" {
			fields[name] = i
		}
	}

	for i := 0; i < typ.NumField(); i++ {
		fieldInfo := typ.Field(i)
		if fieldInfo.Tag.Get("g5ts") != "inline" {
			continue
		}
		extra := make(map[string]json.RawMessage)
		for key, raw := range object {
			if _, known := fields[key]; !known {
				extra[key] = raw
			}
		}
		value.Field(i).Set(reflect.ValueOf(extra))
	}

	for key, raw := range object {
		index, ok := fields[key]
		if !ok {
			continue
		}
		field := value.Field(index)
		decoded, err := portDecodeValue(raw)
		if err != nil {
			return err
		}
		if field.Kind() == reflect.Pointer {
			switch field.Type().Elem().Kind() {
			case reflect.String:
				v, ok := portString(decoded)
				if ok {
					p := reflect.New(field.Type().Elem())
					p.Elem().SetString(v)
					field.Set(p)
				}
				continue
			case reflect.Bool:
				v, ok := portBool(decoded)
				if ok {
					p := reflect.New(field.Type().Elem())
					p.Elem().SetBool(v)
					field.Set(p)
				}
				continue
			case reflect.Int64:
				v, ok := portInt64(decoded)
				if ok {
					p := reflect.New(field.Type().Elem())
					p.Elem().SetInt(v)
					field.Set(p)
				}
				continue
			case reflect.Uint64:
				v, ok := portInt64(decoded)
				if ok && v >= 0 {
					p := reflect.New(field.Type().Elem())
					p.Elem().SetUint(uint64(v))
					field.Set(p)
				}
				continue
			}
		}
		if field.Kind() == reflect.Slice {
			if decoded == nil || decoded == "" {
				field.Set(reflect.MakeSlice(field.Type(), 0, 0))
				continue
			}
		}
		if err := json.Unmarshal(raw, field.Addr().Interface()); err != nil {
			return fmt.Errorf("field %s: %w", key, err)
		}
	}
	for i := 0; i < value.NumField(); i++ {
		field := value.Field(i)
		if field.Kind() == reflect.Slice && field.IsNil() && field.CanSet() {
			field.Set(reflect.MakeSlice(field.Type(), 0, 0))
		}
	}
	return nil
}

func portIsEmpty(value reflect.Value) bool {
	if !value.IsValid() {
		return true
	}
	switch value.Kind() {
	case reflect.Pointer, reflect.Interface:
		return value.IsNil()
	case reflect.Map:
		return value.IsNil() || value.Len() == 0
	case reflect.Slice:
		// A non-nil empty slice represents Some([]), not None, in the Rust API.
		return value.IsNil()
	case reflect.String:
		return value.Len() == 0
	case reflect.Bool:
		return !value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return value.Uint() == 0
	case reflect.Struct, reflect.Array:
		return value.IsZero()
	}
	return false
}

// marshalPortObject implements serde's bool_str01/bool_int01 and flattened
// request maps. Standard encoding/json cannot express either representation.
func marshalPortObject(source any) ([]byte, error) {
	value := reflect.ValueOf(source)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return []byte("null"), nil
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil, fmt.Errorf("g5ts encode source must be a struct")
	}
	object := make(map[string]any)
	typ := value.Type()
	for i := 0; i < typ.NumField(); i++ {
		fieldInfo := typ.Field(i)
		if !fieldInfo.IsExported() {
			continue
		}
		field := value.Field(i)
		if fieldInfo.Tag.Get("g5ts") == "inline" {
			if field.Kind() != reflect.Map {
				return nil, fmt.Errorf("inline field %s must be a map", fieldInfo.Name)
			}
			iter := field.MapRange()
			for iter.Next() {
				object[iter.Key().String()] = iter.Value().Interface()
			}
			continue
		}
		name := portFieldName(fieldInfo)
		if name == "-" {
			continue
		}
		jsonTag := fieldInfo.Tag.Get("json")
		if strings.Contains(jsonTag, "omitempty") && portIsEmpty(field) {
			continue
		}
		item := field.Interface()
		if field.Kind() == reflect.Slice && field.IsNil() {
			item = reflect.MakeSlice(field.Type(), 0, 0).Interface()
		}
		switch fieldInfo.Tag.Get("g5ts") {
		case "boolstr", "boolint":
			v := field
			if v.Kind() == reflect.Pointer {
				if v.IsNil() {
					item = nil
					break
				}
				v = v.Elem()
			}
			if v.Kind() != reflect.Bool {
				return nil, fmt.Errorf("boolean wire field %s is %s", fieldInfo.Name, v.Kind())
			}
			if fieldInfo.Tag.Get("g5ts") == "boolstr" {
				item = boolToZeroOne(v.Bool())
			} else if v.Bool() {
				item = 1
			} else {
				item = 0
			}
		}
		object[name] = item
	}
	return json.Marshal(object)
}

func portSleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func callPortCommand(ctx context.Context, client *G5tsClient, command UbusCommand, out any) error {
	return client.call(ctx, command.Module(), command.Method(), command, out)
}

func portPtr[T any](value T) *T { return &value }
