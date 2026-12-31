package g5ts

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The helpers in this file are private to the firewall, LAN, QoS and DDNS
// ports. They preserve serde's lenient scalar handling and flattened extra
// fields without changing the package's existing compatibility helpers.
type flqdFieldKind uint8

const (
	flqdRawField flqdFieldKind = iota
	flqdStringField
	flqdIntField
	flqdBoolField
	flqdStringListField
	flqdLenientStringsField
)

func flqdDecodeAny(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

func flqdString(value any) (string, bool) {
	switch value := value.(type) {
	case nil:
		return "", false
	case string:
		return value, true
	case json.Number:
		return value.String(), true
	case bool:
		if value {
			return "1", true
		}
		return "0", true
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return "", false
		}
		return string(encoded), true
	}
}

func flqdInt(value any) (int64, bool) {
	switch value := value.(type) {
	case json.Number:
		if number, err := value.Int64(); err == nil {
			return number, true
		}
		number, err := value.Float64()
		return int64(number), err == nil
	case float64:
		return int64(value), true
	case string:
		number, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		return number, err == nil
	case bool:
		if value {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}

func flqdBool(value any) (bool, bool) {
	switch value := value.(type) {
	case bool:
		return value, true
	case json.Number:
		number, err := value.Int64()
		return number != 0, err == nil
	case string:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "on", "yes", "enable", "enabled":
			return true, true
		case "0", "false", "off", "no", "disable", "disabled":
			return false, true
		}
	}
	return false, false
}

func flqdStringList(value any) ([]string, bool) {
	switch value := value.(type) {
	case nil:
		return []string{}, true
	case []any:
		result := make([]string, 0, len(value))
		for _, item := range value {
			if item == nil {
				continue
			}
			if text, ok := item.(string); ok {
				result = append(result, text)
				continue
			}
			encoded, err := json.Marshal(item)
			if err != nil {
				return nil, false
			}
			result = append(result, string(encoded))
		}
		return result, true
	case string:
		if value == "" {
			return []string{}, true
		}
		return strings.Fields(value), true
	case json.Number:
		return []string{value.String()}, true
	default:
		return []string{}, true
	}
}

func flqdLenientStrings(value any) ([]string, bool, error) {
	switch value := value.(type) {
	case nil:
		return []string{}, true, nil
	case string:
		if value == "" {
			return []string{}, true, nil
		}
	case []any:
		result := make([]string, 0, len(value))
		for _, item := range value {
			text, ok := item.(string)
			if !ok {
				encoded, _ := json.Marshal(item)
				return nil, false, fmt.Errorf("expected string array item, got %s", encoded)
			}
			result = append(result, text)
		}
		return result, true, nil
	default:
	}
	encoded, _ := json.Marshal(value)
	return nil, false, fmt.Errorf("expected array, got %s", encoded)
}

func flqdConvertField(kind flqdFieldKind, raw json.RawMessage) (any, bool, error) {
	value, err := flqdDecodeAny(raw)
	if err != nil {
		return nil, false, err
	}
	switch kind {
	case flqdRawField:
		return value, value != nil, nil
	case flqdStringField:
		text, ok := flqdString(value)
		return text, ok, nil
	case flqdIntField:
		number, ok := flqdInt(value)
		return number, ok, nil
	case flqdBoolField:
		boolean, ok := flqdBool(value)
		return boolean, ok, nil
	case flqdStringListField:
		list, ok := flqdStringList(value)
		return list, ok, nil
	case flqdLenientStringsField:
		return flqdLenientStrings(value)
	default:
		return nil, false, fmt.Errorf("unknown field conversion %d", kind)
	}
}

func flqdUnmarshalObject(data []byte, out any, fields map[string]flqdFieldKind) (map[string]any, error) {
	if strings.TrimSpace(string(data)) == "null" {
		return nil, fmt.Errorf("expected object, got null")
	}
	var rawFields map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawFields); err != nil {
		return nil, err
	}
	known := make(map[string]any, len(fields))
	extra := make(map[string]any)
	for name, raw := range rawFields {
		kind, isKnown := fields[name]
		if !isKnown {
			value, err := flqdDecodeAny(raw)
			if err != nil {
				return nil, fmt.Errorf("parse field %s: %w", name, err)
			}
			extra[name] = value
			continue
		}
		value, include, err := flqdConvertField(kind, raw)
		if err != nil {
			return nil, fmt.Errorf("parse field %s: %w", name, err)
		}
		if include {
			known[name] = value
		}
	}
	normalized, err := json.Marshal(known)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(normalized, out); err != nil {
		return nil, err
	}
	return extra, nil
}

func flqdMarshalObject(value any, extra map[string]any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	for name, value := range extra {
		if _, exists := fields[name]; exists {
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		fields[name] = encoded
	}
	return json.Marshal(fields)
}

type flqdNamedSection[T any] struct {
	Name  string
	Value T
}

// flqdUCISections splits UCI's object map, discards dot-prefixed metadata and
// returns sections in .index order with the section name as a tie breaker.
func flqdUCISections[T any](data json.RawMessage) ([]flqdNamedSection[T], error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return []flqdNamedSection[T]{}, nil
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &values); err != nil {
		return nil, err
	}
	type pending struct {
		index int64
		name  string
		data  []byte
	}
	sections := make([]pending, 0, len(values))
	for name, raw := range values {
		var options map[string]json.RawMessage
		if len(bytes.TrimSpace(raw)) == 0 || bytes.TrimSpace(raw)[0] != '{' {
			continue
		}
		if err := json.Unmarshal(raw, &options); err != nil {
			return nil, err
		}
		index := int64(^uint64(0) >> 1)
		if rawIndex, ok := options[".index"]; ok {
			var candidate int64
			if json.Unmarshal(rawIndex, &candidate) == nil {
				index = candidate
			}
		}
		for key := range options {
			if strings.HasPrefix(key, ".") {
				delete(options, key)
			}
		}
		encoded, err := json.Marshal(options)
		if err != nil {
			return nil, err
		}
		sections = append(sections, pending{index: index, name: name, data: encoded})
	}
	sort.Slice(sections, func(i, j int) bool {
		if sections[i].index == sections[j].index {
			return sections[i].name < sections[j].name
		}
		return sections[i].index < sections[j].index
	})
	result := make([]flqdNamedSection[T], 0, len(sections))
	for _, section := range sections {
		var value T
		if err := json.Unmarshal(section.data, &value); err != nil {
			return nil, fmt.Errorf("failed to parse UCI section %s: %w", section.name, err)
		}
		result = append(result, flqdNamedSection[T]{Name: section.name, Value: value})
	}
	return result, nil
}

func flqdReadUCISection[T any](ctx context.Context, client *G5tsClient, config, section string) (T, error) {
	var result T
	var response struct {
		Values json.RawMessage `json:"values"`
	}
	if err := client.call(ctx, "uci", "get", &UciGetCommand{Config: config, Section: &section}, &response); err != nil {
		return result, err
	}
	if err := json.Unmarshal(response.Values, &result); err != nil {
		return result, fmt.Errorf("failed to parse UCI section %s.%s: %w", config, section, err)
	}
	return result, nil
}

func flqdReadUCISections[T any](ctx context.Context, client *G5tsClient, config, sectionType string, filter any) ([]flqdNamedSection[T], error) {
	command := &RouterUCIGetTypeCommand{Config: config, SectionType: sectionType, Filter: filter}
	var response struct {
		Values json.RawMessage `json:"values"`
	}
	if err := client.call(ctx, command.Module(), command.Method(), command, &response); err != nil {
		return nil, fmt.Errorf("failed to read UCI %s sections of type %s: %w", config, sectionType, err)
	}
	return flqdUCISections[T](response.Values)
}

func flqdDecryptBase64(client *G5tsClient, value string) (string, error) {
	plain, err := client.decrypt(value)
	if err != nil {
		return "", err
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(plain))
	if err != nil {
		return "", fmt.Errorf("encrypted value is not base64: %w", err)
	}
	return strings.ToValidUTF8(string(decoded), "�"), nil
}

func flqdEncryptBase64(client *G5tsClient, value string) (string, error) {
	return client.encrypt(base64.StdEncoding.EncodeToString([]byte(value)))
}

func flqdStringPointer(value string) *string { return &value }

func flqdOptionalNonEmpty(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}
	copy := *value
	return &copy
}

func flqdStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
