package g5ts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// APNEntry is an automatic or manual APN profile. Password is decrypted by the
// client methods when router encryption is available; otherwise it is returned
// unchanged, matching decrypt_lossy in the Rust client.
type APNEntry struct {
	ProfileID      *string                    `json:"profileId"`
	ProfileName    *string                    `json:"profilename"`
	APN            *string                    `json:"wanapn"`
	Username       *string                    `json:"username"`
	Password       *string                    `json:"password"`
	PDPType        *int64                     `json:"pdpType"`
	RoamingPDPType *int64                     `json:"roamingPdpType"`
	AuthMode       *int64                     `json:"pppAuthMode"`
	Enabled        *bool                      `json:"isEnable"`
	CID            *int64                     `json:"cid"`
	IsValid        *int64                     `json:"isValid"`
	Extra          map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON accepts the strings, numbers and booleans emitted by different
// G5TS daemons and retains unknown response attributes in Extra.
func (e *APNEntry) UnmarshalJSON(data []byte) error {
	values, err := decodeMap(data)
	if err != nil {
		return err
	}

	*e = APNEntry{Extra: make(map[string]json.RawMessage)}
	for key, value := range values {
		switch key {
		case "profileId":
			e.ProfileID = apnStringPointer(value)
		case "profilename":
			e.ProfileName = apnStringPointer(value)
		case "wanapn":
			e.APN = apnStringPointer(value)
		case "username":
			e.Username = apnStringPointer(value)
		case "password":
			e.Password = apnStringPointer(value)
		case "pdpType":
			e.PDPType = apnInt64Pointer(value)
		case "roamingPdpType":
			e.RoamingPDPType = apnInt64Pointer(value)
		case "pppAuthMode":
			e.AuthMode = apnInt64Pointer(value)
		case "isEnable":
			e.Enabled = apnBoolPointer(value)
		case "cid":
			e.CID = apnInt64Pointer(value)
		case "isValid":
			e.IsValid = apnInt64Pointer(value)
		default:
			raw, err := json.Marshal(value)
			if err != nil {
				return fmt.Errorf("marshal extra APN field %q: %w", key, err)
			}
			e.Extra[key] = raw
		}
	}
	return nil
}

// MarshalJSON mirrors serde(flatten) by writing unknown attributes alongside
// the known firmware fields. Known fields take precedence if Extra was edited
// to contain a conflicting key.
func (e APNEntry) MarshalJSON() ([]byte, error) {
	fields := make(map[string]json.RawMessage, len(e.Extra)+11)
	for key, value := range e.Extra {
		fields[key] = value
	}
	known := map[string]any{
		"profileId":      e.ProfileID,
		"profilename":    e.ProfileName,
		"wanapn":         e.APN,
		"username":       e.Username,
		"password":       e.Password,
		"pdpType":        e.PDPType,
		"roamingPdpType": e.RoamingPDPType,
		"pppAuthMode":    e.AuthMode,
		"isEnable":       e.Enabled,
		"cid":            e.CID,
		"isValid":        e.IsValid,
	}
	for key, value := range known {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("marshal APN field %q: %w", key, err)
		}
		fields[key] = encoded
	}
	return json.Marshal(fields)
}

// ManualAPN contains the writable fields of a manual APN profile.
type ManualAPN struct {
	ProfileName string `json:"profile_name"`
	APN         string `json:"apn"`
	PDPType     int32  `json:"pdp_type"`  // 1 = IPv4, 2 = IPv6, 3 = IPv4v6.
	AuthMode    int32  `json:"auth_mode"` // 0 = none, 1 = PAP, 2 = CHAP.
	Username    string `json:"username"`
	Password    string `json:"password"`
}

// Validate checks the numeric enums understood by zwrt_apn_object.
func (a *ManualAPN) Validate() error {
	if a == nil {
		return fmt.Errorf("manual APN must not be nil")
	}
	if a.ProfileName == "" {
		return fmt.Errorf("profile name must not be empty")
	}
	if a.PDPType < 1 || a.PDPType > 3 {
		return fmt.Errorf("PDP type must be 1 (IPv4), 2 (IPv6) or 3 (IPv4v6)")
	}
	if a.AuthMode < 0 || a.AuthMode > 2 {
		return fmt.Errorf("authentication must be 0 (none), 1 (PAP) or 2 (CHAP)")
	}
	return nil
}

// ManualAPNFromEntry converts a response entry to its writable representation.
func ManualAPNFromEntry(e *APNEntry) ManualAPN {
	if e == nil {
		return ManualAPN{PDPType: 1}
	}
	manual := ManualAPN{
		ProfileName: apnStringOrEmpty(e.ProfileName),
		APN:         apnStringOrEmpty(e.APN),
		PDPType:     1,
		Username:    apnStringOrEmpty(e.Username),
		Password:    apnStringOrEmpty(e.Password),
	}
	if e.PDPType != nil && *e.PDPType >= math.MinInt32 && *e.PDPType <= math.MaxInt32 {
		manual.PDPType = int32(*e.PDPType)
	}
	if e.AuthMode != nil && *e.AuthMode >= math.MinInt32 && *e.AuthMode <= math.MaxInt32 {
		manual.AuthMode = int32(*e.AuthMode)
	}
	return manual
}

// APNSettings contains manual mode and both profile lists.
type APNSettings struct {
	ManualMode bool       `json:"manual_mode"`
	Auto       []APNEntry `json:"auto"`
	Manual     []APNEntry `json:"manual"`
}

// APNManualMode reports whether manual profile selection is active.
func (c *G5tsClient) APNManualMode(ctx context.Context) (bool, error) {
	var response struct {
		APNMode any `json:"apn_mode"`
	}
	if err := c.call(ctx, "zwrt_apn_object", "get_apn_mode", &GetApnModeCommand{}, &response); err != nil {
		return false, fmt.Errorf("failed to get APN mode: %w", err)
	}
	mode, ok := apnInt64(response.APNMode)
	return ok && mode == 1, nil
}

// AutoAPNs returns profiles provisioned for the SIM.
func (c *G5tsClient) AutoAPNs(ctx context.Context) ([]APNEntry, error) {
	var response json.RawMessage
	if err := c.call(ctx, "zwrt_apn_object", "getAutoApnList", &GetAutoApnListCommand{}, &response); err != nil {
		return nil, fmt.Errorf("failed to get automatic APN list: %w", err)
	}
	list, err := decodeAPNList(response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse automatic APN list: %w", err)
	}
	return c.decryptAPNs(list), nil
}

// ManualAPNs returns all user-created APN profiles.
func (c *G5tsClient) ManualAPNs(ctx context.Context) ([]APNEntry, error) {
	var response json.RawMessage
	if err := c.call(ctx, "zwrt_apn_object", "getManuApnList", &GetManuApnListCommand{}, &response); err != nil {
		return nil, fmt.Errorf("failed to get manual APN list: %w", err)
	}
	list, err := decodeAPNList(response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse manual APN list: %w", err)
	}
	return c.decryptAPNs(list), nil
}

// GetAPNSettings reads manual mode followed by automatic and manual lists.
func (c *G5tsClient) GetAPNSettings(ctx context.Context) (*APNSettings, error) {
	manualMode, err := c.APNManualMode(ctx)
	if err != nil {
		return nil, err
	}
	automatic, err := c.AutoAPNs(ctx)
	if err != nil {
		return nil, err
	}
	manual, err := c.ManualAPNs(ctx)
	if err != nil {
		return nil, err
	}
	return &APNSettings{ManualMode: manualMode, Auto: automatic, Manual: manual}, nil
}

// ActiveAPN returns the APN on the default PDP context (CID 1).
func (c *G5tsClient) ActiveAPN(ctx context.Context) (*APNEntry, error) {
	var entry APNEntry
	if err := c.call(ctx, "zwrt_apn_object", "getApnAtCid", NewGetApnAtCidCommand(), &entry); err != nil {
		return nil, fmt.Errorf("failed to get active APN: %w", err)
	}
	if entry.Password != nil {
		password := c.decryptLossy(*entry.Password)
		entry.Password = &password
	}
	return &entry, nil
}

// AddManualAPN creates a unique profile and returns its firmware profile ID.
func (c *G5tsClient) AddManualAPN(ctx context.Context, apn *ManualAPN) (string, error) {
	if err := apn.Validate(); err != nil {
		return "", err
	}
	manual, err := c.ManualAPNs(ctx)
	if err != nil {
		return "", err
	}
	for _, entry := range manual {
		if entry.ProfileName != nil && *entry.ProfileName == apn.ProfileName {
			return "", fmt.Errorf("a profile named %q already exists", apn.ProfileName)
		}
	}

	password, err := c.encrypt(apn.Password)
	if err != nil {
		return "", err
	}
	command := &AddManuApnCommand{
		ProfileName: apn.ProfileName,
		PDPType:     apn.PDPType,
		APN:         apn.APN,
		PPPAuthMode: apn.AuthMode,
		Username:    apn.Username,
		Password:    password,
	}
	if err := c.call(ctx, command.Module(), command.Method(), command, nil); err != nil {
		return "", fmt.Errorf("failed to add APN profile: %w", err)
	}

	manual, err = c.ManualAPNs(ctx)
	if err != nil {
		return "", err
	}
	for _, entry := range manual {
		if entry.ProfileName != nil && *entry.ProfileName == apn.ProfileName && entry.ProfileID != nil {
			return *entry.ProfileID, nil
		}
	}
	return "", fmt.Errorf("added profile %q not found", apn.ProfileName)
}

// ModifyManualAPN updates an existing manual profile.
func (c *G5tsClient) ModifyManualAPN(ctx context.Context, profileID string, apn *ManualAPN) error {
	if err := apn.Validate(); err != nil {
		return err
	}
	password, err := c.encrypt(apn.Password)
	if err != nil {
		return err
	}
	command := &EditManuApnCommand{
		ProfileName: apn.ProfileName,
		PDPType:     apn.PDPType,
		APN:         apn.APN,
		PPPAuthMode: apn.AuthMode,
		Username:    apn.Username,
		Password:    password,
		ProfileID:   profileID,
	}
	if err := c.call(ctx, command.Module(), command.Method(), command, nil); err != nil {
		return fmt.Errorf("failed to modify APN profile: %w", err)
	}
	return nil
}

// DeleteManualAPN deletes a profile, rejecting deletion of the profile in use.
func (c *G5tsClient) DeleteManualAPN(ctx context.Context, profileID string) error {
	manual, err := c.ManualAPNs(ctx)
	if err != nil {
		return err
	}
	var entry *APNEntry
	for i := range manual {
		if manual[i].ProfileID != nil && *manual[i].ProfileID == profileID {
			entry = &manual[i]
			break
		}
	}
	if entry == nil {
		return fmt.Errorf("no manual APN profile %q", profileID)
	}
	if entry.Enabled != nil && *entry.Enabled {
		manualMode, err := c.APNManualMode(ctx)
		if err != nil {
			return err
		}
		if manualMode {
			return fmt.Errorf("profile %q is in use", profileID)
		}
	}
	command := &DeleteManuApnCommand{ProfileID: profileID}
	if err := c.call(ctx, command.Module(), command.Method(), command, nil); err != nil {
		return fmt.Errorf("failed to delete APN profile: %w", err)
	}
	return nil
}

// SelectAPN selects automatic profiles when profileID is nil. Otherwise it sets
// manual mode and enables that profile, in the same order as the Rust client.
func (c *G5tsClient) SelectAPN(ctx context.Context, profileID *string) error {
	manual := profileID != nil
	mode := 0
	if manual {
		mode = 1
	}
	command := &SetApnModeCommand{ApnMode: mode}
	if err := c.call(ctx, command.Module(), command.Method(), command, nil); err != nil {
		return fmt.Errorf("failed to set APN mode: %w", err)
	}
	if !manual {
		return nil
	}
	enable := &EnableManuApnCommand{ProfileID: *profileID}
	if err := c.call(ctx, enable.Module(), enable.Method(), enable, nil); err != nil {
		return fmt.Errorf("failed to enable APN profile: %w", err)
	}
	return nil
}

func (c *G5tsClient) decryptAPNs(list []APNEntry) []APNEntry {
	for i := range list {
		if list[i].Password != nil {
			password := c.decryptLossy(*list[i].Password)
			list[i].Password = &password
		}
	}
	return list
}

func decodeAPNList(data json.RawMessage) ([]APNEntry, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, err
	}
	list := make([]APNEntry, 0)
	raw, ok := object["apnListArray"]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) || bytes.Equal(bytes.TrimSpace(raw), []byte(`""`)) {
		return list, nil
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("expected apnListArray array: %w", err)
	}
	return list, nil
}

func apnStringPointer(value any) *string {
	if value == nil {
		return nil
	}
	var output string
	switch value := value.(type) {
	case string:
		output = value
	case json.Number:
		output = value.String()
	case float64:
		output = strconv.FormatFloat(value, 'f', -1, 64)
	case bool:
		if value {
			output = "1"
		} else {
			output = "0"
		}
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil
		}
		output = string(encoded)
	}
	return &output
}

func apnInt64Pointer(value any) *int64 {
	parsed, ok := apnInt64(value)
	if !ok {
		return nil
	}
	return &parsed
}

func apnInt64(value any) (int64, bool) {
	switch value := value.(type) {
	case json.Number:
		if parsed, err := value.Int64(); err == nil {
			return parsed, true
		}
		parsed, err := value.Float64()
		return int64(parsed), err == nil
	case float64:
		return int64(value), true
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		return parsed, err == nil
	case bool:
		if value {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}

func apnBoolPointer(value any) *bool {
	parsed, ok := boolValue(value)
	if !ok {
		return nil
	}
	return &parsed
}

func apnStringOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
