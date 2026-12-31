package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

var (
	ndssSMSCommandTimeout = 60 * time.Second
	ndssSMSPollInterval   = time.Second
	ndssSMSNow            = time.Now
)

// SMSCommand identifies an asynchronous zwrt_wms_get_cmd_status operation.
type SMSCommand int32

const (
	SMSCommandInit        SMSCommand = 1
	SMSCommandSetSettings SMSCommand = 3
	SMSCommandSend        SMSCommand = 4
	SMSCommandSaveDraft   SMSCommand = 5
	SMSCommandDelete      SMSCommand = 6
)

func (s SMSCommand) String() string {
	switch s {
	case SMSCommandInit:
		return "init"
	case SMSCommandSetSettings:
		return "set settings"
	case SMSCommandSend:
		return "send"
	case SMSCommandSaveDraft:
		return "save draft"
	case SMSCommandDelete:
		return "delete"
	default:
		return fmt.Sprintf("command %d", int32(s))
	}
}

// RawSMSMessage is an encrypted SMS row returned by the firmware.
type RawSMSMessage struct {
	ID                   *int64  `json:"id"`
	Number               string  `json:"number"`
	Content              string  `json:"content"`
	Date                 string  `json:"date"`
	Tag                  *string `json:"tag"`
	DraftGroupID         *string `json:"draft_group_id"`
	MemStore             *string `json:"mem_store"`
	ReceivedAllConcatSMS *string `json:"received_all_concat_sms"`
}

func (r *RawSMSMessage) UnmarshalJSON(data []byte) error {
	type plain RawSMSMessage
	return ndssUnmarshal(data, (*plain)(r))
}

type ndssRawSMSList struct {
	Messages []RawSMSMessage
}

func (r *ndssRawSMSList) UnmarshalJSON(data []byte) error {
	var raw struct {
		Messages json.RawMessage `json:"messages"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Messages = make([]RawSMSMessage, 0)
	trimmed := strings.TrimSpace(string(raw.Messages))
	if trimmed == "" || trimmed == "null" || trimmed == `""` {
		return nil
	}
	return json.Unmarshal(raw.Messages, &r.Messages)
}

// SMSDataCommand controls the low-level zte_libwms_get_sms_data query.
// Use DefaultSMSDataCommand for the web UI defaults.
type SMSDataCommand struct {
	Page        uint32 `json:"page"`
	DataPerPage uint32 `json:"data_per_page"`
	MemStore    int32  `json:"mem_store"`
	Tags        int32  `json:"tags"`
	OrderBy     string `json:"order_by"`
}

// DefaultSMSDataCommand returns page 0, 500 rows, device storage, all tags,
// newest message first.
func DefaultSMSDataCommand() SMSDataCommand {
	return SMSDataCommand{
		Page:        0,
		DataPerPage: 500,
		MemStore:    1,
		Tags:        10,
		OrderBy:     "order by id desc",
	}
}

// SMSTag is the decoded message state.
type SMSTag string

const (
	SMSTagRead       SMSTag = "read"
	SMSTagUnread     SMSTag = "unread"
	SMSTagSent       SMSTag = "sent"
	SMSTagSendFailed SMSTag = "send_failed"
	SMSTagDraft      SMSTag = "draft"
)

func ndssSMSTagFromCode(code string) SMSTag {
	switch code {
	case "1":
		return SMSTagUnread
	case "2":
		return SMSTagSent
	case "3":
		return SMSTagSendFailed
	case "4":
		return SMSTagDraft
	default:
		return SMSTagRead
	}
}

func ndssSMSTagCode(tag SMSTag) (int32, error) {
	switch tag {
	case SMSTagRead:
		return 0, nil
	case SMSTagUnread:
		return 1, nil
	case SMSTagSent:
		return 2, nil
	case SMSTagSendFailed:
		return 3, nil
	case SMSTagDraft:
		return 4, nil
	default:
		return 0, fmt.Errorf("invalid SMS tag %q", tag)
	}
}

// SMSStorage selects router memory or SIM storage.
type SMSStorage string

const (
	SMSStorageDevice SMSStorage = "device"
	SMSStorageSIM    SMSStorage = "sim"
)

// SMSFilter controls decoded message listing. A nil Tag lists all states; a
// nil Limit uses 500. The zero Storage value means device memory.
type SMSFilter struct {
	Storage SMSStorage
	Tag     *SMSTag
	Limit   *uint32
}

// SMSValidity controls how long the SMS center keeps an undelivered message.
type SMSValidity string

const (
	SMSValidityTwelveHours SMSValidity = "twelve_hours"
	SMSValidityOneDay      SMSValidity = "one_day"
	SMSValidityOneWeek     SMSValidity = "one_week"
	SMSValidityLargest     SMSValidity = "largest"
)

func ndssSMSValidityFromCode(raw json.RawMessage) SMSValidity {
	code, ok := ndssJSONInt64(raw)
	if !ok {
		return SMSValidityTwelveHours
	}
	switch code {
	case 167:
		return SMSValidityOneDay
	case 173:
		return SMSValidityOneWeek
	case 244, 255:
		return SMSValidityLargest
	default:
		return SMSValidityTwelveHours
	}
}

func ndssSMSValidityCode(validity SMSValidity) (string, error) {
	switch validity {
	case SMSValidityTwelveHours, SMSValidityOneDay, SMSValidityOneWeek, SMSValidityLargest:
		return string(validity), nil
	default:
		return "", fmt.Errorf("invalid SMS validity %q", validity)
	}
}

// SMSSettings contains SMS center, validity and delivery-report preferences.
type SMSSettings struct {
	Validity       SMSValidity `json:"validity"`
	CenterNumber   string      `json:"center_number"`
	DeliveryReport bool        `json:"delivery_report"`
}

// SMSCommandStatus is returned by zwrt_wms_get_cmd_status. Result is 1 while
// in progress, 2 on failure and 3 when done.
type SMSCommandStatus struct {
	Command *int64 `json:"sms_cmd"`
	Result  *int64 `json:"sms_cmd_status_result"`
}

func (s *SMSCommandStatus) UnmarshalJSON(data []byte) error {
	type plain SMSCommandStatus
	return ndssUnmarshal(data, (*plain)(s))
}

// SMSMessage is a decrypted and decoded message.
type SMSMessage struct {
	ID        uint64     `json:"id"`
	Number    string     `json:"number"`
	Content   string     `json:"content"`
	Timestamp *time.Time `json:"timestamp,omitempty"`
	Tag       SMSTag     `json:"tag"`
	Storage   SMSStorage `json:"storage"`
	GroupID   *string    `json:"group_id,omitempty"`
	Complete  bool       `json:"complete"`
}

// SMSStatusReport is a network delivery report. Content is decrypted but is
// deliberately not UTF-16 decoded because reports use network-specific text.
type SMSStatusReport struct {
	ID        uint64     `json:"id"`
	Number    string     `json:"number"`
	Content   string     `json:"content"`
	Timestamp *time.Time `json:"timestamp,omitempty"`
}

// SMSCapacity contains device and SIM storage totals and unread counts.
type SMSCapacity struct {
	DeviceTotal    uint32 `json:"device_total"`
	DeviceReceived uint32 `json:"device_received"`
	DeviceSent     uint32 `json:"device_sent"`
	DeviceDrafts   uint32 `json:"device_drafts"`
	DeviceUnread   uint32 `json:"device_unread"`
	SIMTotal       uint32 `json:"sim_total"`
	SIMReceived    uint32 `json:"sim_received"`
	SIMSent        uint32 `json:"sim_sent"`
	SIMDrafts      uint32 `json:"sim_drafts"`
	SIMUnread      uint32 `json:"sim_unread"`
}

// DeviceUsed returns received + sent + draft messages in router memory.
func (s SMSCapacity) DeviceUsed() uint32 {
	return s.DeviceReceived + s.DeviceSent + s.DeviceDrafts
}

// SIMUsed returns received + sent + draft messages on the SIM.
func (s SMSCapacity) SIMUsed() uint32 {
	return s.SIMReceived + s.SIMSent + s.SIMDrafts
}

// SMSEncoding is the value sent in encode_type.
type SMSEncoding string

const (
	SMSEncodingGSM7    SMSEncoding = "GSM7_default"
	SMSEncodingUnicode SMSEncoding = "UNICODE"
)

// GSM 03.38 basic characters (as UTF-16 code units) treated as 7-bit by the web UI.
var ndssGSM7Table = [...]uint16{
	0x000A, 0x000C, 0x000D, 0x0020, 0x0021, 0x0022, 0x0023, 0x0024, 0x0025, 0x0026, 0x0027, 0x0028,
	0x0029, 0x002A, 0x002B, 0x002C, 0x002D, 0x002E, 0x002F, 0x0030, 0x0031, 0x0032, 0x0033, 0x0034,
	0x0035, 0x0036, 0x0037, 0x0038, 0x0039, 0x003A, 0x003B, 0x003C, 0x003D, 0x003E, 0x003F, 0x0040,
	0x0041, 0x0042, 0x0043, 0x0044, 0x0045, 0x0046, 0x0047, 0x0048, 0x0049, 0x004A, 0x004B, 0x004C,
	0x004D, 0x004E, 0x004F, 0x0050, 0x0051, 0x0052, 0x0053, 0x0054, 0x0055, 0x0056, 0x0057, 0x0058,
	0x0059, 0x005A, 0x005B, 0x005C, 0x005D, 0x005E, 0x005F, 0x0061, 0x0062, 0x0063, 0x0064, 0x0065,
	0x0066, 0x0067, 0x0068, 0x0069, 0x006A, 0x006B, 0x006C, 0x006D, 0x006E, 0x006F, 0x0070, 0x0071,
	0x0072, 0x0073, 0x0074, 0x0075, 0x0076, 0x0077, 0x0078, 0x0079, 0x007A, 0x007B, 0x007C, 0x007D,
	0x007E, 0x00A0, 0x00A1, 0x00A3, 0x00A4, 0x00A5, 0x00A7, 0x00BF, 0x00C4, 0x00C5, 0x00C6, 0x00C7,
	0x00C9, 0x00D1, 0x00D6, 0x00D8, 0x00DC, 0x00DF, 0x00E0, 0x00E4, 0x00E5, 0x00E6, 0x00E8, 0x00E9,
	0x00EC, 0x00F1, 0x00F2, 0x00F6, 0x00F8, 0x00F9, 0x00FC, 0x0393, 0x0394, 0x0398, 0x039B, 0x039E,
	0x03A0, 0x03A3, 0x03A6, 0x03A8, 0x03A9, 0x20AC,
}

// DetectSMSEncoding applies the web UI's GSM-7 character allowlist. Empty text
// is GSM-7; any non-BMP or other non-allowlisted character selects Unicode.
func DetectSMSEncoding(message string) SMSEncoding {
	for _, unit := range utf16.Encode([]rune(message)) {
		found := false
		for _, candidate := range ndssGSM7Table {
			if unit == candidate {
				found = true
				break
			}
		}
		if !found {
			return SMSEncodingUnicode
		}
	}
	return SMSEncodingGSM7
}

// EncodeSMSText writes each UTF-16 code unit as four upper-case hexadecimal
// digits. Non-BMP characters use proper surrogate pairs.
func EncodeSMSText(text string) string {
	units := utf16.Encode([]rune(text))
	var encoded strings.Builder
	encoded.Grow(len(units) * 4)
	for _, unit := range units {
		fmt.Fprintf(&encoded, "%04X", unit)
	}
	return encoded.String()
}

// DecodeSMSText decodes UTF-16 code units from chunks of up to four hex
// digits. Invalid chunks are skipped, a short final chunk is accepted, and
// tab/NUL units are dropped like the router web UI decoder.
func DecodeSMSText(encoded string) string {
	units := make([]uint16, 0, len(encoded)/4)
	for len(encoded) > 0 {
		chunkSize := 4
		if len(encoded) < chunkSize {
			chunkSize = len(encoded)
		}
		unit, err := strconv.ParseUint(encoded[:chunkSize], 16, 16)
		if err == nil && unit != 0x0009 && unit != 0x0000 {
			units = append(units, uint16(unit))
		}
		encoded = encoded[chunkSize:]
	}
	return string(utf16.Decode(units))
}

// ParseSMSDate parses YY,MM,DD,hh,mm,ss,±tz (or semicolon separators), where
// the zone is in quarter hours. A missing/invalid zone defaults to UTC.
func ParseSMSDate(date string) *time.Time {
	parts := strings.Split(strings.ReplaceAll(date, ";", ","), ",")
	if len(parts) < 6 {
		return nil
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	numbers := make([]uint64, 6)
	for i := range numbers {
		value, err := strconv.ParseUint(parts[i], 10, 32)
		if err != nil {
			return nil
		}
		numbers[i] = value
	}
	quarters := int64(0)
	if len(parts) > 6 && parts[6] != "" {
		parsed, err := strconv.ParseInt(parts[6], 10, 32)
		if err == nil {
			quarters = parsed
		}
	}
	offset := quarters * 15 * 60
	if offset <= -24*60*60 || offset >= 24*60*60 {
		return nil
	}
	year := 2000 + int(numbers[0])
	value := time.Date(year, time.Month(numbers[1]), int(numbers[2]),
		int(numbers[3]), int(numbers[4]), int(numbers[5]), 0, time.FixedZone("", int(offset)))
	// time.Date normalizes invalid dates; GSM/chrono rejects them instead.
	if value.Year() != year || int(value.Month()) != int(numbers[1]) || value.Day() != int(numbers[2]) ||
		value.Hour() != int(numbers[3]) || value.Minute() != int(numbers[4]) || value.Second() != int(numbers[5]) {
		return nil
	}
	return &value
}

// FormatSMSTime formats local time as YY;MM;DD;hh;mm;ss;±h like getCurrentTimeString.
func FormatSMSTime(value time.Time) string {
	_, offsetSeconds := value.Zone()
	hours := offsetSeconds / 3600
	zone := strconv.Itoa(hours)
	if offsetSeconds > 0 {
		zone = "+" + zone
	}
	return fmt.Sprintf("%02d;%02d;%02d;%02d;%02d;%02d;%s",
		value.Year()%100, int(value.Month()), value.Day(),
		value.Hour(), value.Minute(), value.Second(), zone)
}

func ndssJoinSMSIDs(ids []uint64) string {
	var joined strings.Builder
	for _, id := range ids {
		joined.WriteString(strconv.FormatUint(id, 10))
		joined.WriteByte(';')
	}
	return joined.String()
}

// SMSSettings reads SMS center, validity and delivery-report settings.
func (c *G5tsClient) SMSSettings(ctx context.Context) (SMSSettings, error) {
	var raw struct {
		SCA          json.RawMessage `json:"sca"`
		Validity     json.RawMessage `json:"tp_validity_period"`
		StatusReport json.RawMessage `json:"status_report_on"`
	}
	if err := c.call(ctx, "zwrt_wms", "zte_wms_get_parameter", map[string]any{}, &raw); err != nil {
		return SMSSettings{}, fmt.Errorf("get SMS settings: %w", err)
	}
	center, _ := ndssJSONString(raw.SCA)
	status, _ := ndssJSONInt64(raw.StatusReport)
	return SMSSettings{
		Validity:       ndssSMSValidityFromCode(raw.Validity),
		CenterNumber:   center,
		DeliveryReport: status == 1,
	}, nil
}

// SetSMSSettings updates settings in device memory and waits for command 3.
func (c *G5tsClient) SetSMSSettings(ctx context.Context, settings SMSSettings) error {
	validity, err := ndssSMSValidityCode(settings.Validity)
	if err != nil {
		return err
	}
	if err := c.call(ctx, "zwrt_wms", "zte_wms_set_parameter", map[string]any{
		"tp_validity_period": validity,
		"sca":                settings.CenterNumber,
		"status_report_on":   strconv.Itoa(ndssZeroOne(settings.DeliveryReport)),
		"mem_store":          1,
	}, nil); err != nil {
		return fmt.Errorf("set SMS settings: %w", err)
	}
	return c.WaitSMSCommand(ctx, SMSCommandSetSettings)
}

// SMSMessages returns decrypted and UTF-16-decoded messages.
func (c *G5tsClient) SMSMessages(ctx context.Context, filter SMSFilter) ([]SMSMessage, error) {
	query := DefaultSMSDataCommand()
	switch filter.Storage {
	case "", SMSStorageDevice:
		query.MemStore = 1
	case SMSStorageSIM:
		query.MemStore = 0
	default:
		return nil, fmt.Errorf("invalid SMS storage %q", filter.Storage)
	}
	if filter.Limit != nil {
		query.DataPerPage = *filter.Limit
	}
	if filter.Tag != nil {
		tag, err := ndssSMSTagCode(*filter.Tag)
		if err != nil {
			return nil, err
		}
		query.Tags = tag
	}
	raw, err := c.fetchSMSList(ctx, "zte_libwms_get_sms_data", query)
	if err != nil {
		return nil, fmt.Errorf("get SMS messages: %w", err)
	}
	numberHex := c.smsNumberHexEncoded(ctx)
	messages := make([]SMSMessage, 0, len(raw.Messages))
	for _, message := range raw.Messages {
		decoded, err := c.decodeSMSMessage(message, numberHex)
		if err != nil {
			return nil, err
		}
		messages = append(messages, decoded)
	}
	return messages, nil
}

// RawSMSMessages lists SMS rows without decrypting or UTF-16 decoding them.
func (c *G5tsClient) RawSMSMessages(ctx context.Context, query SMSDataCommand) ([]RawSMSMessage, error) {
	raw, err := c.fetchSMSList(ctx, "zte_libwms_get_sms_data", query)
	if err != nil {
		return nil, fmt.Errorf("get SMS messages: %w", err)
	}
	return raw.Messages, nil
}

func (c *G5tsClient) fetchSMSList(ctx context.Context, method string, args any) (ndssRawSMSList, error) {
	var raw ndssRawSMSList
	if err := c.call(ctx, "zwrt_wms", method, args, &raw); err != nil {
		return ndssRawSMSList{}, err
	}
	return raw, nil
}

// SMSStatusReports returns decrypted delivery reports and numbers.
func (c *G5tsClient) SMSStatusReports(ctx context.Context) ([]SMSStatusReport, error) {
	raw, err := c.fetchSMSList(ctx, "zwrt_wms_get_status_rpt_data", map[string]any{
		"page": uint32(0), "data_per_page": uint32(500),
	})
	if err != nil {
		return nil, fmt.Errorf("get SMS status reports: %w", err)
	}
	numberHex := c.smsNumberHexEncoded(ctx)
	reports := make([]SMSStatusReport, 0, len(raw.Messages))
	for _, message := range raw.Messages {
		id, err := ndssSMSID(message)
		if err != nil {
			return nil, err
		}
		number, err := c.decodeSMSNumber(message.Number, numberHex)
		if err != nil {
			return nil, err
		}
		content, err := c.decrypt(message.Content)
		if err != nil {
			return nil, fmt.Errorf("decrypt SMS status report content: %w", err)
		}
		reports = append(reports, SMSStatusReport{
			ID: id, Number: number, Content: content, Timestamp: ParseSMSDate(message.Date),
		})
	}
	return reports, nil
}

// SendSMS encrypts and sends to each recipient sequentially, waiting for
// command 4 after each recipient. No network call is made for an empty list.
func (c *G5tsClient) SendSMS(ctx context.Context, numbers []string, message string) error {
	if len(numbers) == 0 {
		return fmt.Errorf("no recipient given")
	}
	encoding := DetectSMSEncoding(message)
	encodedMessage := EncodeSMSText(message)
	for _, number := range numbers {
		encryptedNumber, err := c.encrypt(number)
		if err != nil {
			return fmt.Errorf("encrypt SMS recipient: %w", err)
		}
		encryptedMessage, err := c.encrypt(encodedMessage)
		if err != nil {
			return fmt.Errorf("encrypt SMS content: %w", err)
		}
		if err := c.call(ctx, "zwrt_wms", "zte_libwms_send_sms", map[string]any{
			"number":       encryptedNumber,
			"sms_time":     FormatSMSTime(ndssSMSNow()),
			"message_body": encryptedMessage,
			"id":           "-1",
			"encode_type":  string(encoding),
		}, nil); err != nil {
			return fmt.Errorf("send SMS to %s: %w", number, err)
		}
		if err := c.WaitSMSCommand(ctx, SMSCommandSend); err != nil {
			return fmt.Errorf("send SMS to %s: %w", number, err)
		}
	}
	return nil
}

// SaveSMSDraft saves a draft, or overwrites an existing draft when replace is non-nil.
func (c *G5tsClient) SaveSMSDraft(ctx context.Context, numbers []string, message string, replace *uint64) error {
	var recipients strings.Builder
	for _, number := range numbers {
		recipients.WriteString(number)
		recipients.WriteByte(';')
	}
	encryptedRecipients, err := c.encrypt(recipients.String())
	if err != nil {
		return fmt.Errorf("encrypt SMS draft recipients: %w", err)
	}
	encryptedMessage, err := c.encrypt(EncodeSMSText(message))
	if err != nil {
		return fmt.Errorf("encrypt SMS draft content: %w", err)
	}
	index := int64(-1)
	if replace != nil {
		index = int64(*replace)
	}
	if err := c.call(ctx, "zwrt_wms", "zwrt_wms_write_sms", map[string]any{
		"message":        encryptedMessage,
		"number":         encryptedRecipients,
		"index":          index,
		"encode_type":    string(DetectSMSEncoding(message)),
		"sms_time":       FormatSMSTime(ndssSMSNow()),
		"draft_group_id": "",
	}, nil); err != nil {
		return fmt.Errorf("save SMS draft: %w", err)
	}
	return c.WaitSMSCommand(ctx, SMSCommandSaveDraft)
}

// DeleteSMS deletes IDs in one request and waits for asynchronous command 6.
func (c *G5tsClient) DeleteSMS(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}
	if err := c.call(ctx, "zwrt_wms", "zwrt_wms_delete_sms", map[string]any{
		"id": ndssJoinSMSIDs(ids),
	}, nil); err != nil {
		return fmt.Errorf("delete SMS: %w", err)
	}
	return c.WaitSMSCommand(ctx, SMSCommandDelete)
}

// MarkSMSRead marks all supplied IDs as read. This operation is synchronous.
func (c *G5tsClient) MarkSMSRead(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}
	if err := c.call(ctx, "zwrt_wms", "zwrt_wms_modify_tag", map[string]any{
		"id": ndssJoinSMSIDs(ids), "tag": 0,
	}, nil); err != nil {
		return fmt.Errorf("mark SMS as read: %w", err)
	}
	return nil
}

// SMSCapacity returns device/SIM storage totals and unread counts.
func (c *G5tsClient) SMSCapacity(ctx context.Context) (SMSCapacity, error) {
	var raw struct {
		NVTotal      json.RawMessage `json:"sms_nv_total"`
		NVReceived   json.RawMessage `json:"sms_nv_rev_total"`
		NVSent       json.RawMessage `json:"sms_nv_send_total"`
		NVDrafts     json.RawMessage `json:"sms_nv_draftbox_total"`
		DeviceUnread json.RawMessage `json:"sms_dev_unread_num"`
		SIMTotal     json.RawMessage `json:"sms_sim_total"`
		SIMReceived  json.RawMessage `json:"sms_sim_rev_total"`
		SIMSent      json.RawMessage `json:"sms_sim_send_total"`
		SIMDrafts    json.RawMessage `json:"sms_sim_draftbox_total"`
		SIMUnread    json.RawMessage `json:"sms_sim_unread_num"`
	}
	if err := c.call(ctx, "zwrt_wms", "zwrt_wms_get_wms_capacity", map[string]any{}, &raw); err != nil {
		return SMSCapacity{}, fmt.Errorf("get SMS capacity: %w", err)
	}
	return SMSCapacity{
		DeviceTotal: ndssSMSCount(raw.NVTotal), DeviceReceived: ndssSMSCount(raw.NVReceived),
		DeviceSent: ndssSMSCount(raw.NVSent), DeviceDrafts: ndssSMSCount(raw.NVDrafts),
		DeviceUnread: ndssSMSCount(raw.DeviceUnread), SIMTotal: ndssSMSCount(raw.SIMTotal),
		SIMReceived: ndssSMSCount(raw.SIMReceived), SIMSent: ndssSMSCount(raw.SIMSent),
		SIMDrafts: ndssSMSCount(raw.SIMDrafts), SIMUnread: ndssSMSCount(raw.SIMUnread),
	}, nil
}

func ndssSMSCount(raw json.RawMessage) uint32 {
	value, ok := ndssJSONInt64(raw)
	if !ok || value < 0 || uint64(value) > uint64(^uint32(0)) {
		return 0
	}
	return uint32(value)
}

// SMSReady reports whether asynchronous initialization (command 1) is done.
func (c *G5tsClient) SMSReady(ctx context.Context) (bool, error) {
	status, err := c.SMSCommandStatus(ctx, SMSCommandInit)
	if err != nil {
		return false, err
	}
	return status.Result != nil && *status.Result == 3, nil
}

// SMSCommandStatus gets one asynchronous SMS command's current status.
func (c *G5tsClient) SMSCommandStatus(ctx context.Context, command SMSCommand) (SMSCommandStatus, error) {
	var status SMSCommandStatus
	if err := c.call(ctx, "zwrt_wms", "zwrt_wms_get_cmd_status", map[string]any{
		"sms_cmd": int32(command),
	}, &status); err != nil {
		return SMSCommandStatus{}, fmt.Errorf("get SMS command status: %w", err)
	}
	return status, nil
}

// WaitSMSCommand polls once per second for up to 60 seconds. Context
// cancellation interrupts both sleeping and an in-flight request.
func (c *G5tsClient) WaitSMSCommand(ctx context.Context, command SMSCommand) error {
	deadline := time.Now().Add(ndssSMSCommandTimeout)
	for {
		if err := ndssSleep(ctx, ndssSMSPollInterval); err != nil {
			return err
		}
		status, err := c.SMSCommandStatus(ctx, command)
		if err != nil {
			return err
		}
		if status.Result != nil {
			switch *status.Result {
			case 3:
				return nil
			case 2:
				return fmt.Errorf("router reported failure for SMS %s", command)
			}
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("timed out waiting for SMS %s", command)
		}
	}
}

// smsNumberHexEncoded deliberately falls back to plain numbers if UCI cannot
// be read. A readable config with a missing/non-zero value implies hex.
func (c *G5tsClient) smsNumberHexEncoded(ctx context.Context) bool {
	var config struct {
		NumberEncoding json.RawMessage `json:"zte_wms_number_encode"`
	}
	if err := ndssUCISection(ctx, c, "zwrt_wms", "config", &config); err != nil {
		return false
	}
	encoding, ok := ndssJSONString(config.NumberEncoding)
	return !ok || encoding != "0"
}

func (c *G5tsClient) decodeSMSNumber(encrypted string, hexEncoded bool) (string, error) {
	plain, err := c.decrypt(encrypted)
	if err != nil {
		return "", fmt.Errorf("decrypt SMS number: %w", err)
	}
	if hexEncoded && ndssLooksLikeHex16(plain) {
		return DecodeSMSText(plain), nil
	}
	return plain, nil
}

func (c *G5tsClient) decodeSMSMessage(message RawSMSMessage, numberHex bool) (SMSMessage, error) {
	id, err := ndssSMSID(message)
	if err != nil {
		return SMSMessage{}, err
	}
	number, err := c.decodeSMSNumber(message.Number, numberHex)
	if err != nil {
		return SMSMessage{}, err
	}
	content, err := c.decrypt(message.Content)
	if err != nil {
		return SMSMessage{}, fmt.Errorf("decrypt SMS content: %w", err)
	}
	tag := "0"
	if message.Tag != nil {
		tag = *message.Tag
	}
	storage := SMSStorageDevice
	if message.MemStore != nil && (*message.MemStore == "sim" || *message.MemStore == "0") {
		storage = SMSStorageSIM
	}
	var groupID *string
	if message.DraftGroupID != nil && *message.DraftGroupID != "" {
		groupID = message.DraftGroupID
	}
	complete := message.ReceivedAllConcatSMS == nil || *message.ReceivedAllConcatSMS != "0"
	return SMSMessage{
		ID: id, Number: number, Content: DecodeSMSText(content), Timestamp: ParseSMSDate(message.Date),
		Tag: ndssSMSTagFromCode(tag), Storage: storage, GroupID: groupID, Complete: complete,
	}, nil
}

func ndssSMSID(message RawSMSMessage) (uint64, error) {
	if message.ID == nil || *message.ID < 0 {
		return 0, fmt.Errorf("SMS without valid id")
	}
	return uint64(*message.ID), nil
}

func ndssLooksLikeHex16(value string) bool {
	if value == "" || len(value)%4 != 0 {
		return false
	}
	for i := 0; i < len(value); i++ {
		if !((value[i] >= '0' && value[i] <= '9') ||
			(value[i] >= 'a' && value[i] <= 'f') || (value[i] >= 'A' && value[i] <= 'F')) {
			return false
		}
	}
	return true
}
