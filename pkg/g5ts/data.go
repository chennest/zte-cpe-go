package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// WWANInterface is the response of zwrt_data.get_wwaniface.
type WWANInterface struct {
	CID               *int64                     `json:"cid"`
	ConnectMode       *int64                     `json:"connect_mode"`
	Enable            *bool                      `json:"enable"`
	RoamEnable        *bool                      `json:"roam_enable"`
	ConnectStatus     *string                    `json:"connect_status"`
	RollConnectStatus *string                    `json:"roll_connect_status"`
	ConnectFailCount  *int64                     `json:"connect_fail_count"`
	IPv4DeviceName    *string                    `json:"ipv4_dev_name"`
	IPv4Address       *string                    `json:"ipv4_address"`
	IPv4Gateway       *string                    `json:"ipv4_gateway"`
	IPv4Netmask       *string                    `json:"ipv4_netmask"`
	IPv4DNSPreferred  *string                    `json:"ipv4_dns_prefer"`
	IPv4DNSStandby    *string                    `json:"ipv4_dns_standby"`
	IPv6DeviceName    *string                    `json:"ipv6_dev_name"`
	IPv6Address       *string                    `json:"ipv6_address"`
	IPv6Gateway       *string                    `json:"ipv6_gateway"`
	IPv6DNSPreferred  *string                    `json:"ipv6_dns_prefer"`
	IPv6DNSStandby    *string                    `json:"ipv6_dns_standby"`
	Extra             map[string]json.RawMessage `json:"-"`
}

func (w *WWANInterface) UnmarshalJSON(data []byte) error {
	type plain WWANInterface
	return ndssUnmarshal(data, (*plain)(w))
}

// WWANInterfaceSettings contains partial set_wwaniface changes. Nil fields
// are omitted and therefore left unchanged by the router.
type WWANInterfaceSettings struct {
	Enable      *bool
	AutoConnect *bool
	Roaming     *bool
}

// TrafficStats contains mobile WAN counters. Month fields count since the
// last automatic/manual statistics reset.
type TrafficStats struct {
	CID                 *int64                     `json:"cid"`
	MonthTime           *uint64                    `json:"month_time"`
	MonthTxBytes        *uint64                    `json:"month_tx_bytes"`
	MonthRxBytes        *uint64                    `json:"month_rx_bytes"`
	MonthTxPackets      *uint64                    `json:"month_tx_packets"`
	MonthRxPackets      *uint64                    `json:"month_rx_packets"`
	MonthTxDropPackets  *uint64                    `json:"month_tx_drop_packets"`
	MonthRxDropPackets  *uint64                    `json:"month_rx_drop_packets"`
	MonthTxErrorPackets *uint64                    `json:"month_tx_error_packets"`
	MonthRxErrorPackets *uint64                    `json:"month_rx_error_packets"`
	Extra               map[string]json.RawMessage `json:"-"`
}

func (t *TrafficStats) UnmarshalJSON(data []byte) error {
	type plain TrafficStats
	return ndssUnmarshal(data, (*plain)(t))
}

// MonthTotalBytes returns uploaded plus downloaded bytes, treating missing counters as zero.
func (t TrafficStats) MonthTotalBytes() uint64 {
	var tx, rx uint64
	if t.MonthTxBytes != nil {
		tx = *t.MonthTxBytes
	}
	if t.MonthRxBytes != nil {
		rx = *t.MonthRxBytes
	}
	return tx + rx
}

// TrafficLimitType selects connection-time or data-volume accounting.
type TrafficLimitType int32

const (
	TrafficLimitTime TrafficLimitType = 1
	TrafficLimitData TrafficLimitType = 2
)

// RawTrafficLimit is the unmodified response of get_wwandst_monthlimit.
type RawTrafficLimit struct {
	CID                   *int64                     `json:"cid"`
	Enable                *bool                      `json:"enable"`
	LimitType             *int64                     `json:"type"`
	Value                 *uint64                    `json:"value"`
	Ratio                 *int64                     `json:"ratio"`
	Overflow              *bool                      `json:"overflow"`
	FluxLimitedDisconnect *bool                      `json:"flux_limited_disconnect"`
	Extra                 map[string]json.RawMessage `json:"-"`
}

func (r *RawTrafficLimit) UnmarshalJSON(data []byte) error {
	type plain RawTrafficLimit
	return ndssUnmarshal(data, (*plain)(r))
}

// TrafficLimit is the normalized monthly limit configuration.
type TrafficLimit struct {
	Enabled   bool             `json:"enabled"`
	LimitType TrafficLimitType `json:"limit_type"`
	// Value is seconds for TrafficLimitTime and the router's native data unit
	// for TrafficLimitData. The router API does not identify that unit.
	Value        uint64 `json:"value"`
	AlertPercent int32  `json:"alert_percent"`
}

// TrafficLimit normalizes the raw response. Any type other than 1 is treated
// as data, matching the router web UI.
func (r RawTrafficLimit) TrafficLimit() TrafficLimit {
	limit := TrafficLimit{LimitType: TrafficLimitData}
	if r.Enable != nil {
		limit.Enabled = *r.Enable
	}
	if r.LimitType != nil && *r.LimitType == 1 {
		limit.LimitType = TrafficLimitTime
	}
	if r.Value != nil {
		limit.Value = *r.Value
	}
	if r.Ratio != nil && *r.Ratio >= math.MinInt32 && *r.Ratio <= math.MaxInt32 {
		limit.AlertPercent = int32(*r.Ratio)
	}
	return limit
}

// TrafficClearDay controls the automatic monthly statistics reset.
type TrafficClearDay struct {
	CID      *int64                     `json:"cid"`
	Enable   *bool                      `json:"enable"`
	ClearDay *int64                     `json:"clearday"`
	Extra    map[string]json.RawMessage `json:"-"`
}

func (t *TrafficClearDay) UnmarshalJSON(data []byte) error {
	type plain TrafficClearDay
	return ndssUnmarshal(data, (*plain)(t))
}

// WWANInterface returns mobile WAN connection, roaming and address information.
func (c *G5tsClient) WWANInterface(ctx context.Context) (WWANInterface, error) {
	var iface WWANInterface
	if err := c.call(ctx, "zwrt_data", "get_wwaniface", map[string]any{
		"source_module": "web", "cid": 1,
	}, &iface); err != nil {
		return WWANInterface{}, fmt.Errorf("get WAN interface: %w", err)
	}
	return iface, nil
}

// SetWWANInterface applies only non-nil connection, dial-mode or roaming changes.
func (c *G5tsClient) SetWWANInterface(ctx context.Context, settings WWANInterfaceSettings) error {
	args := map[string]any{"source_module": "web", "cid": 1}
	if settings.Enable != nil {
		args["enable"] = ndssZeroOne(*settings.Enable)
	}
	if settings.AutoConnect != nil {
		args["connect_mode"] = ndssZeroOne(*settings.AutoConnect)
	}
	if settings.Roaming != nil {
		args["roam_enable"] = ndssZeroOne(*settings.Roaming)
	}
	if err := c.call(ctx, "zwrt_data", "set_wwaniface", args, nil); err != nil {
		return fmt.Errorf("set WAN interface: %w", err)
	}
	return nil
}

// TrafficStats returns monthly mobile traffic counters (statistics type 2).
func (c *G5tsClient) TrafficStats(ctx context.Context) (TrafficStats, error) {
	return c.TrafficStatsOfType(ctx, 2)
}

// TrafficStatsOfType returns counters for a firmware-specific statistics type.
func (c *G5tsClient) TrafficStatsOfType(ctx context.Context, statsType int32) (TrafficStats, error) {
	var stats TrafficStats
	if err := c.call(ctx, "zwrt_data", "get_wwandst", map[string]any{
		"source_module": "web", "cid": 1, "type": statsType,
	}, &stats); err != nil {
		return TrafficStats{}, fmt.Errorf("get traffic statistics: %w", err)
	}
	return stats, nil
}

// RawTrafficLimit returns all monthly limit fields, including overflow state.
func (c *G5tsClient) RawTrafficLimit(ctx context.Context) (RawTrafficLimit, error) {
	var limit RawTrafficLimit
	if err := c.call(ctx, "zwrt_data", "get_wwandst_monthlimit", map[string]any{
		"source_module": "web", "cid": 1,
	}, &limit); err != nil {
		return RawTrafficLimit{}, fmt.Errorf("get traffic limit: %w", err)
	}
	return limit, nil
}

// TrafficLimit returns the normalized monthly limit.
func (c *G5tsClient) TrafficLimit(ctx context.Context) (TrafficLimit, error) {
	raw, err := c.RawTrafficLimit(ctx)
	if err != nil {
		return TrafficLimit{}, err
	}
	return raw.TrafficLimit(), nil
}

// SetTrafficLimit enables or disables the monthly limit. Type, value and ratio
// are sent only while enabling, exactly as the web UI does.
func (c *G5tsClient) SetTrafficLimit(ctx context.Context, limit TrafficLimit) error {
	if limit.Enabled && (limit.AlertPercent < 1 || limit.AlertPercent > 100) {
		return fmt.Errorf("alert threshold must be 1-100 %%")
	}
	args := map[string]any{
		"source_module": "web", "cid": 1, "enable": ndssZeroOne(limit.Enabled),
	}
	if limit.Enabled {
		args["type"] = int32(limit.LimitType)
		args["value"] = strconv.FormatUint(limit.Value, 10)
		args["ratio"] = limit.AlertPercent
	}
	if err := c.call(ctx, "zwrt_data", "set_wwandst_monthlimit", args, nil); err != nil {
		return fmt.Errorf("set traffic limit: %w", err)
	}
	return nil
}

// TrafficClearDay returns the automatic monthly reset settings.
func (c *G5tsClient) TrafficClearDay(ctx context.Context) (TrafficClearDay, error) {
	var clearDay TrafficClearDay
	if err := c.call(ctx, "zwrt_data", "get_wwandst_clearday", map[string]any{
		"source_module": "web", "cid": 1,
	}, &clearDay); err != nil {
		return TrafficClearDay{}, fmt.Errorf("get traffic reset day: %w", err)
	}
	return clearDay, nil
}

// SetTrafficClearDay enables/disables automatic monthly reset on day 1-31.
// The day remains mandatory while disabling to match the firmware API.
func (c *G5tsClient) SetTrafficClearDay(ctx context.Context, enabled bool, day uint8) error {
	if day < 1 || day > 31 {
		return fmt.Errorf("day must be 1-31")
	}
	if err := c.call(ctx, "zwrt_data", "set_wwandst_clearday", map[string]any{
		"source_module": "web", "cid": 1,
		"enable": ndssZeroOne(enabled), "clearday": day,
	}, nil); err != nil {
		return fmt.Errorf("set traffic reset day: %w", err)
	}
	return nil
}

// CalibrateTraffic corrects the current month counter. Value uses seconds for
// TrafficLimitTime and the router's native data unit for TrafficLimitData.
func (c *G5tsClient) CalibrateTraffic(ctx context.Context, kind TrafficLimitType, value uint64) error {
	if err := c.call(ctx, "zwrt_data", "set_wwandst_calibmonth", map[string]any{
		"source_module": "web", "cid": 1,
		"type": int32(kind), "value": strconv.FormatUint(value, 10),
	}, nil); err != nil {
		return fmt.Errorf("calibrate traffic statistics: %w", err)
	}
	return nil
}
