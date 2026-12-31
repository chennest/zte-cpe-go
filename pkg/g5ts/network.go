package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// LTEBands is the set of LTE bands offered by the router web UI for band locking.
var LTEBands = [...]uint16{1, 3, 7, 8, 20, 28, 32, 38, 40, 41, 42, 43}

// NRBands is the set of NR bands offered by the router web UI for SA and NSA locking.
var NRBands = [...]uint16{1, 3, 7, 8, 20, 28, 38, 40, 41, 75, 77, 78}

const ndssAntennaNoSignalDBM int64 = -140

var (
	ndssNetworkPollInterval = time.Second
	ndssNetworkScanTimeout  = 180 * time.Second
	ndssNetworkRegTimeout   = 120 * time.Second
	ndssAntennaSettle       = 2 * time.Second
)

// NetworkInfo is the response of nwinfo_get_netinfo. Signal values are dBm
// (RSRP and RSSI) or dB (RSRQ and SNR). Nil means the firmware omitted the
// field or returned an empty/non-numeric value.
type NetworkInfo struct {
	NetSelect           *string                    `json:"net_select"`
	NetSelectMode       *string                    `json:"net_select_mode"`
	NetworkType         *string                    `json:"network_type"`
	DomainStat          *string                    `json:"domain_stat"`
	SignalBar           *int64                     `json:"signalbar"`
	SIMCardRoam         *string                    `json:"simcard_roam"`
	NetworkProvider     *string                    `json:"network_provider"`
	NetworkProviderFull *string                    `json:"network_provider_fullname"`
	RMCC                *int64                     `json:"rmcc"`
	RMNC                *int64                     `json:"rmnc"`
	LACCode             *int64                     `json:"lac_code"`
	WANActiveBand       *string                    `json:"wan_active_band"`
	WANActiveChannel    *int64                     `json:"wan_active_channel"`
	CellID              *int64                     `json:"cell_id"`
	LTEPCI              *int64                     `json:"lte_pci"`
	Bandwidth           *string                    `json:"bandwidth"`
	LTERSRP             *int64                     `json:"lte_rsrp"`
	LTERSRQ             *int64                     `json:"lte_rsrq"`
	LTERSSI             *int64                     `json:"lte_rssi"`
	LTESNR              *float64                   `json:"lte_snr"`
	LTECA               *string                    `json:"lteca"`
	LTECASig            *string                    `json:"ltecasig"`
	LTECAState          *int64                     `json:"lteca_state"`
	LTENeighborCell     *string                    `json:"lte_neighbor_cell"`
	NR5GActionBand      *string                    `json:"nr5g_action_band"`
	NR5GActionChannel   *int64                     `json:"nr5g_action_channel"`
	NR5GCellID          *int64                     `json:"nr5g_cell_id"`
	NR5GPCI             *int64                     `json:"nr5g_pci"`
	NR5GBandwidth       *string                    `json:"nr5g_bandwidth"`
	NR5GRSRP            *int64                     `json:"nr5g_rsrp"`
	NR5GRSRQ            *int64                     `json:"nr5g_rsrq"`
	NR5GRSSI            *int64                     `json:"nr5g_rssi"`
	NR5GSNR             *float64                   `json:"nr5g_snr"`
	NRCA                *string                    `json:"nrca"`
	NRNeighborCell      *string                    `json:"nr_neighbor_cell"`
	RSSI                *int64                     `json:"rssi"`
	RSCP                *int64                     `json:"rscp"`
	ECIO                *string                    `json:"ecio"`
	LockLTECell         *string                    `json:"lock_lte_cell"`
	LockNRCell          *string                    `json:"lock_nr_cell"`
	LTEBandLock         *string                    `json:"lte_band_lock"`
	GWBandLock          *string                    `json:"gw_band_lock"`
	LTEBand             *string                    `json:"lte_band"`
	NR5GNSABandLock     *string                    `json:"nr5g_nsa_band_lock"`
	NR5GSABandLock      *string                    `json:"nr5g_sa_band_lock"`
	NR5GNRDCBandLock    *string                    `json:"nr5g_nrdc_band_lock"`
	NITZSyncFlag        *int64                     `json:"nitz_sync_flag"`
	NITZTimezone        *string                    `json:"nitz_timezone"`
	Extra               map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON accepts the mixed scalar types emitted by different firmware versions.
func (n *NetworkInfo) UnmarshalJSON(data []byte) error {
	type plain NetworkInfo
	return ndssUnmarshal(data, (*plain)(n))
}

// LTEBands returns the enabled LTE bands parsed from lte_band.
func (n NetworkInfo) LTEBands() []uint16 {
	return ndssParseBandList(n.LTEBand)
}

// NRSABands returns the enabled standalone NR bands.
func (n NetworkInfo) NRSABands() []uint16 {
	return ndssParseBandList(n.NR5GSABandLock)
}

// NRNSABands returns the enabled non-standalone NR bands.
func (n NetworkInfo) NRNSABands() []uint16 {
	return ndssParseBandList(n.NR5GNSABandLock)
}

// NRCellLock parses lock_nr_cell in pci,arfcn,band form.
func (n NetworkInfo) NRCellLock() *NRCellLock {
	if n.LockNRCell == nil {
		return nil
	}
	parts := strings.Split(strings.TrimSpace(*n.LockNRCell), ",")
	if len(parts) < 3 {
		return nil
	}
	pci, err := strconv.ParseUint(strings.TrimSpace(parts[0]), 10, 16)
	if err != nil {
		return nil
	}
	arfcn, err := strconv.ParseUint(strings.TrimSpace(parts[1]), 10, 32)
	if err != nil {
		return nil
	}
	band, err := strconv.ParseUint(strings.TrimLeft(strings.TrimSpace(parts[2]), "nN"), 10, 16)
	if err != nil {
		return nil
	}
	return &NRCellLock{PCI: uint16(pci), ARFCN: uint32(arfcn), Band: uint16(band)}
}

// BandLocks returns all band and cell lock settings in one value.
func (n NetworkInfo) BandLocks() BandLocks {
	return BandLocks{
		LTEBands:    n.LTEBands(),
		LTEBandMask: ndssNonEmptyString(n.LTEBandLock),
		NRSABands:   n.NRSABands(),
		NRNSABands:  n.NRNSABands(),
		NRCell:      n.NRCellLock(),
		LTECell:     ndssNonEmptyString(n.LockLTECell),
	}
}

func ndssNonEmptyString(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}
	return value
}

func ndssParseBandList(list *string) []uint16 {
	bands := make([]uint16, 0)
	if list == nil {
		return bands
	}
	for _, item := range strings.Split(*list, ",") {
		item = strings.TrimLeft(strings.TrimSpace(item), "nN")
		band, err := strconv.ParseUint(item, 10, 16)
		if err == nil {
			bands = append(bands, uint16(band))
		}
	}
	return bands
}

func ndssJoinBands(bands []uint16) (string, error) {
	if len(bands) == 0 {
		return "", fmt.Errorf("at least one band is required")
	}
	parts := make([]string, len(bands))
	for i, band := range bands {
		parts[i] = strconv.FormatUint(uint64(band), 10)
	}
	return strings.Join(parts, ","), nil
}

// BandLocks describes currently selected bands and cells.
type BandLocks struct {
	LTEBands    []uint16    `json:"lte_bands"`
	LTEBandMask *string     `json:"lte_band_mask"`
	NRSABands   []uint16    `json:"nr_sa_bands"`
	NRNSABands  []uint16    `json:"nr_nsa_bands"`
	NRCell      *NRCellLock `json:"nr_cell"`
	// LTECell is the raw lock_lte_cell value. LTE cell locking is read-only over ubus.
	LTECell *string `json:"lte_cell"`
}

// NRCellLock identifies an NR cell. Band omits the leading n.
type NRCellLock struct {
	PCI   uint16 `json:"pci"`
	ARFCN uint32 `json:"arfcn"`
	Band  uint16 `json:"band"`
}

// NetworkSelection is the router's net_select value.
type NetworkSelection string

const (
	NetworkSelectionAuto     NetworkSelection = "NETWORK_auto"
	NetworkSelectionLTEAndNR NetworkSelection = "4G_AND_5G"
	NetworkSelectionNSA      NetworkSelection = "LTE_AND_5G"
	NetworkSelectionOnlyNR   NetworkSelection = "Only_5G"
	NetworkSelectionOnlyLTE  NetworkSelection = "Only_LTE"
)

// String returns the wire value used by the router.
func (n NetworkSelection) String() string { return string(n) }

// ParseNetworkSelection parses one of the five values accepted by the router.
func ParseNetworkSelection(value string) (NetworkSelection, bool) {
	selection := NetworkSelection(value)
	switch selection {
	case NetworkSelectionAuto, NetworkSelectionLTEAndNR, NetworkSelectionNSA,
		NetworkSelectionOnlyNR, NetworkSelectionOnlyLTE:
		return selection, true
	default:
		return "", false
	}
}

// ScannedNetwork is one operator returned by a manual scan.
type ScannedNetwork struct {
	State     int32  `json:"state"`
	ShortName string `json:"short_name"`
	Numeric   string `json:"numeric"`
	RAT       int32  `json:"rat"`
}

// ParseScanResults parses state,"name",numeric,rat;... from the router.
func ParseScanResults(contents string) []ScannedNetwork {
	results := make([]ScannedNetwork, 0)
	for _, entry := range strings.Split(contents, ";") {
		fields := strings.Split(entry, ",")
		if len(fields) < 4 {
			continue
		}
		state, err := strconv.ParseInt(strings.TrimSpace(fields[0]), 10, 32)
		if err != nil {
			continue
		}
		rat, err := strconv.ParseInt(strings.TrimSpace(fields[3]), 10, 32)
		if err != nil {
			continue
		}
		var numeric strings.Builder
		for _, r := range fields[2] {
			if r >= '0' && r <= '9' {
				numeric.WriteRune(r)
			}
		}
		results = append(results, ScannedNetwork{
			State:     int32(state),
			ShortName: strings.ReplaceAll(fields[1], "\"", ""),
			Numeric:   numeric.String(),
			RAT:       int32(rat),
		})
	}
	return results
}

// AntennaMode selects internal or external antennas.
type AntennaMode string

const (
	AntennaInternal AntennaMode = "internal"
	AntennaExternal AntennaMode = "external"
)

func (a AntennaMode) String() string { return string(a) }

// AntennaState is UCI zte_nwinfo.ant_ext_inter_state.
type AntennaState struct {
	AntState          *string                    `json:"ant_state"`
	AntExtToInterFlag *string                    `json:"ant_ext_to_inter_flag"`
	Extra             map[string]json.RawMessage `json:"-"`
}

func (a *AntennaState) UnmarshalJSON(data []byte) error {
	type plain AntennaState
	return ndssUnmarshal(data, (*plain)(a))
}

// AntennaRSRP is UCI zte_nwinfo.ant_ext_int_ant_rsrp, in dBm per antenna port.
type AntennaRSRP struct {
	IntRSRP0 *int64                     `json:"int_rsrp0"`
	IntRSRP1 *int64                     `json:"int_rsrp1"`
	ExtRSRP0 *int64                     `json:"ext_rsrp0"`
	ExtRSRP1 *int64                     `json:"ext_rsrp1"`
	Extra    map[string]json.RawMessage `json:"-"`
}

func (a *AntennaRSRP) UnmarshalJSON(data []byte) error {
	type plain AntennaRSRP
	return ndssUnmarshal(data, (*plain)(a))
}

// ExternalUsable applies the web UI check: both external ports must report
// RSRP greater than -140 dBm.
func (a AntennaRSRP) ExternalUsable() bool {
	return a.ExtRSRP0 != nil && a.ExtRSRP1 != nil &&
		*a.ExtRSRP0 > ndssAntennaNoSignalDBM && *a.ExtRSRP1 > ndssAntennaNoSignalDBM
}

// SignalDetectProgress is returned by nwinfo_get_progress_and_quality.
type SignalDetectProgress struct {
	Progress *int64                     `json:"progress"`
	Quality  *int64                     `json:"quality"`
	Extra    map[string]json.RawMessage `json:"-"`
}

func (s *SignalDetectProgress) UnmarshalJSON(data []byte) error {
	type plain SignalDetectProgress
	return ndssUnmarshal(data, (*plain)(s))
}

// Done reports whether detection has reached progress 4.
func (s SignalDetectProgress) Done() bool {
	return s.Progress != nil && *s.Progress == 4
}

// SignalQualityRecord is a saved position with quality and Unix time in milliseconds.
type SignalQualityRecord struct {
	ID       string `json:"id"`
	Location string `json:"location"`
	Quality  *int64 `json:"quality"`
	Date     *int64 `json:"date"`
}

type ndssRawSignalQualityRecord struct {
	Location *string `json:"location"`
	Quality  *int64  `json:"quality"`
	Date     *int64  `json:"date"`
}

// NetworkInfo returns typed radio, operator and lock information.
func (c *G5tsClient) NetworkInfo(ctx context.Context) (NetworkInfo, error) {
	var info NetworkInfo
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_get_netinfo", map[string]any{}, &info); err != nil {
		return NetworkInfo{}, fmt.Errorf("get network info: %w", err)
	}
	return info, nil
}

// SetNetworkSelection selects automatic, combined, NSA, SA-only or LTE-only mode.
func (c *G5tsClient) SetNetworkSelection(ctx context.Context, mode NetworkSelection) error {
	if _, ok := ParseNetworkSelection(string(mode)); !ok {
		return fmt.Errorf("invalid network selection %q", mode)
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_set_netselect", map[string]any{
		"net_select": string(mode),
	}, nil); err != nil {
		return fmt.Errorf("set network mode: %w", err)
	}
	return nil
}

// BandLocks returns current LTE/NR band and cell locks.
func (c *G5tsClient) BandLocks(ctx context.Context) (BandLocks, error) {
	info, err := c.NetworkInfo(ctx)
	if err != nil {
		return BandLocks{}, err
	}
	return info.BandLocks(), nil
}

// SetLTEBands sets the exact ordered band list without sorting or deduplication.
func (c *G5tsClient) SetLTEBands(ctx context.Context, bands []uint16) error {
	joined, err := ndssJoinBands(bands)
	if err != nil {
		return err
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_set_lte_ext_band", map[string]any{
		"lte_band": joined,
	}, nil); err != nil {
		return fmt.Errorf("set LTE bands: %w", err)
	}
	return nil
}

// LockLTEBands sorts and deduplicates bands. Nil restores every LTE band
// offered by the web UI; an explicitly empty non-nil slice is invalid.
func (c *G5tsClient) LockLTEBands(ctx context.Context, bands []uint16) error {
	if bands == nil {
		bands = append([]uint16(nil), LTEBands[:]...)
	} else {
		set := make(map[uint16]struct{}, len(bands))
		for _, band := range bands {
			set[band] = struct{}{}
		}
		unique := make([]uint16, 0, len(set))
		for band := range set {
			unique = append(unique, band)
		}
		bands = unique
	}
	sort.Slice(bands, func(i, j int) bool { return bands[i] < bands[j] })
	return c.SetLTEBands(ctx, bands)
}

// SetNRSABands locks standalone NR to the supplied bands.
func (c *G5tsClient) SetNRSABands(ctx context.Context, bands []uint16) error {
	joined, err := ndssJoinBands(bands)
	if err != nil {
		return err
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_set_sa_bandlock", map[string]any{
		"nr5g_sa_band_lock": joined,
	}, nil); err != nil {
		return fmt.Errorf("set NR SA bands: %w", err)
	}
	return nil
}

// SetNRNSABands locks non-standalone NR to the supplied bands.
func (c *G5tsClient) SetNRNSABands(ctx context.Context, bands []uint16) error {
	joined, err := ndssJoinBands(bands)
	if err != nil {
		return err
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_set_sa_bandlock", map[string]any{
		"nr5g_band": joined,
		"nr5g_type": "1",
	}, nil); err != nil {
		return fmt.Errorf("set NR NSA bands: %w", err)
	}
	return nil
}

// LockNRCell locks the modem to one NR cell.
func (c *G5tsClient) LockNRCell(ctx context.Context, cell NRCellLock) error {
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_lock_nr_cell", map[string]any{
		"lock_nr_pci":       strconv.FormatUint(uint64(cell.PCI), 10),
		"lock_nr_earfcn":    strconv.FormatUint(uint64(cell.ARFCN), 10),
		"lock_nr_cell_band": strconv.FormatUint(uint64(cell.Band), 10),
	}, nil); err != nil {
		return fmt.Errorf("lock NR cell: %w", err)
	}
	return nil
}

// ResetBandCellLocks resets all band and cell locks. The router needs about
// 25 seconds to apply this; this method only waits for the RPC response.
func (c *G5tsClient) ResetBandCellLocks(ctx context.Context) error {
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_reset_band_cell_setting", map[string]any{}, nil); err != nil {
		return fmt.Errorf("reset band and cell locks: %w", err)
	}
	return nil
}

// NetworkScanStart starts a manual operator scan.
func (c *G5tsClient) NetworkScanStart(ctx context.Context) error {
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_manual_scan", map[string]any{}, nil); err != nil {
		return fmt.Errorf("start network scan: %w", err)
	}
	return nil
}

// NetworkScanStatus returns manual_selecting, manual_search_fail or a done state.
func (c *G5tsClient) NetworkScanStatus(ctx context.Context) (string, error) {
	var response struct {
		Status json.RawMessage `json:"m_netselect_status"`
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_m_netselect_status", map[string]any{}, &response); err != nil {
		return "", fmt.Errorf("get network scan status: %w", err)
	}
	status, _ := ndssJSONString(response.Status)
	return status, nil
}

// NetworkScanResults parses the current scan contents without starting a scan.
func (c *G5tsClient) NetworkScanResults(ctx context.Context) ([]ScannedNetwork, error) {
	var response struct {
		Contents json.RawMessage `json:"m_netselect_contents"`
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_m_netselect_contents", map[string]any{}, &response); err != nil {
		return nil, fmt.Errorf("get network scan results: %w", err)
	}
	contents, _ := ndssJSONString(response.Contents)
	return ParseScanResults(contents), nil
}

// ScanNetworks starts a scan and waits up to 180 seconds for a result.
func (c *G5tsClient) ScanNetworks(ctx context.Context) ([]ScannedNetwork, error) {
	if err := c.NetworkScanStart(ctx); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(ndssNetworkScanTimeout)
	for {
		if err := ndssSleep(ctx, ndssNetworkPollInterval); err != nil {
			return nil, err
		}
		status, err := c.NetworkScanStatus(ctx)
		if err != nil {
			return nil, err
		}
		switch status {
		case "manual_selecting":
			if !time.Now().Before(deadline) {
				return nil, fmt.Errorf("timed out waiting for network scan")
			}
		case "manual_search_fail":
			return nil, fmt.Errorf("network scan failed")
		default:
			return c.NetworkScanResults(ctx)
		}
	}
}

// NetworkRegisterStart begins registration with a numeric operator and RAT from a scan.
func (c *G5tsClient) NetworkRegisterStart(ctx context.Context, numeric string, rat int32) error {
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_manual_register", map[string]any{
		"m_mcc_mnc": numeric,
		"m_rat":     strconv.FormatInt(int64(rat), 10),
	}, nil); err != nil {
		return fmt.Errorf("start network registration: %w", err)
	}
	return nil
}

// NetworkRegisterResult returns manual_success, manual_fail or a pending value.
func (c *G5tsClient) NetworkRegisterResult(ctx context.Context) (string, error) {
	var response struct {
		Result json.RawMessage `json:"m_netselect_result"`
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_m_netselect_result", map[string]any{}, &response); err != nil {
		return "", fmt.Errorf("get network registration result: %w", err)
	}
	result, _ := ndssJSONString(response.Result)
	return result, nil
}

// RegisterNetwork starts registration and waits up to 120 seconds for the outcome.
func (c *G5tsClient) RegisterNetwork(ctx context.Context, numeric string, rat int32) error {
	validRAT := false
	for _, candidate := range []int32{0, 2, 7, 9, 11, 12, 13, 14} {
		if rat == candidate {
			validRAT = true
			break
		}
	}
	if numeric == "" || !validRAT {
		return fmt.Errorf("invalid operator %q or access technology %d", numeric, rat)
	}
	if err := c.NetworkRegisterStart(ctx, numeric, rat); err != nil {
		return err
	}
	deadline := time.Now().Add(ndssNetworkRegTimeout)
	for {
		if err := ndssSleep(ctx, ndssNetworkPollInterval); err != nil {
			return err
		}
		result, err := c.NetworkRegisterResult(ctx)
		if err != nil {
			return err
		}
		switch result {
		case "manual_success":
			return nil
		case "manual_fail":
			return fmt.Errorf("registration on %s failed", numeric)
		default:
			if !time.Now().Before(deadline) {
				return fmt.Errorf("timed out waiting for registration on %s", numeric)
			}
		}
	}
}

// AntennaState returns the selected antenna mode and transition flag.
func (c *G5tsClient) AntennaState(ctx context.Context) (AntennaState, error) {
	var state AntennaState
	if err := ndssUCISection(ctx, c, "zte_nwinfo", "ant_ext_inter_state", &state); err != nil {
		return AntennaState{}, fmt.Errorf("get antenna state: %w", err)
	}
	return state, nil
}

// AntennaRSRP returns internal and external antenna RSRP values.
func (c *G5tsClient) AntennaRSRP(ctx context.Context) (AntennaRSRP, error) {
	var rsrp AntennaRSRP
	if err := ndssUCISection(ctx, c, "zte_nwinfo", "ant_ext_int_ant_rsrp", &rsrp); err != nil {
		return AntennaRSRP{}, fmt.Errorf("get antenna RSRP: %w", err)
	}
	return rsrp, nil
}

// SetAntenna selects internal or external antennas.
func (c *G5tsClient) SetAntenna(ctx context.Context, mode AntennaMode) error {
	if mode != AntennaInternal && mode != AntennaExternal {
		return fmt.Errorf("invalid antenna mode %q", mode)
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_set_external_ant", map[string]any{
		"ant_ext_inter_state": string(mode),
	}, nil); err != nil {
		return fmt.Errorf("set antenna: %w", err)
	}
	return nil
}

// UseExternalAntenna switches externally, waits two seconds, checks both
// ports, and switches back internally if either has no usable signal.
func (c *G5tsClient) UseExternalAntenna(ctx context.Context) (AntennaRSRP, error) {
	if err := c.SetAntenna(ctx, AntennaExternal); err != nil {
		return AntennaRSRP{}, err
	}
	if err := ndssSleep(ctx, ndssAntennaSettle); err != nil {
		return AntennaRSRP{}, err
	}
	rsrp, err := c.AntennaRSRP(ctx)
	if err != nil {
		return AntennaRSRP{}, err
	}
	if !rsrp.ExternalUsable() {
		if err := c.SetAntenna(ctx, AntennaInternal); err != nil {
			return rsrp, fmt.Errorf("restore internal antenna: %w", err)
		}
		return rsrp, fmt.Errorf("no signal on the external antennas (RSRP %s / %s), switched back to internal",
			ndssOptionalIntString(rsrp.ExtRSRP0), ndssOptionalIntString(rsrp.ExtRSRP1))
	}
	return rsrp, nil
}

func ndssOptionalIntString(value *int64) string {
	if value == nil {
		return "unknown"
	}
	return strconv.FormatInt(*value, 10)
}

// SignalDetectStart starts signal quality detection.
func (c *G5tsClient) SignalDetectStart(ctx context.Context) error {
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_start_detect_signal_quality", map[string]any{}, nil); err != nil {
		return fmt.Errorf("start signal quality detection: %w", err)
	}
	return nil
}

// SignalDetectCancel cancels signal quality detection.
func (c *G5tsClient) SignalDetectCancel(ctx context.Context) error {
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_end_detect_signal_quality", map[string]any{}, nil); err != nil {
		return fmt.Errorf("cancel signal quality detection: %w", err)
	}
	return nil
}

// SignalDetectProgress reads progress (0-4) and quality (0-4).
func (c *G5tsClient) SignalDetectProgress(ctx context.Context) (SignalDetectProgress, error) {
	var progress SignalDetectProgress
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_get_progress_and_quality", map[string]any{}, &progress); err != nil {
		return SignalDetectProgress{}, fmt.Errorf("get signal quality detection progress: %w", err)
	}
	return progress, nil
}

// DetectSignalQuality starts detection and waits up to 180 seconds for quality 0-4.
func (c *G5tsClient) DetectSignalQuality(ctx context.Context) (int64, error) {
	if err := c.SignalDetectStart(ctx); err != nil {
		return 0, err
	}
	deadline := time.Now().Add(ndssNetworkScanTimeout)
	for {
		if err := ndssSleep(ctx, ndssNetworkPollInterval); err != nil {
			return 0, err
		}
		progress, err := c.SignalDetectProgress(ctx)
		if err != nil {
			return 0, err
		}
		if progress.Done() {
			if progress.Quality == nil {
				return 0, fmt.Errorf("router reported no quality value")
			}
			return *progress.Quality, nil
		}
		if !time.Now().Before(deadline) {
			_ = c.SignalDetectCancel(ctx)
			return 0, fmt.Errorf("timed out waiting for signal quality detection")
		}
	}
}

// SignalQualityRecords returns saved detections oldest first.
func (c *G5tsClient) SignalQualityRecords(ctx context.Context) ([]SignalQualityRecord, error) {
	var response struct {
		Values json.RawMessage `json:"values"`
	}
	if err := c.call(ctx, "uci", "get", map[string]any{
		"config": "zte_nwinfo",
		"type":   "detect_quality_recorder",
	}, &response); err != nil {
		return nil, fmt.Errorf("get signal quality records: %w", err)
	}
	var sections map[string]json.RawMessage
	if len(response.Values) != 0 && string(response.Values) != "null" {
		if err := json.Unmarshal(response.Values, &sections); err != nil {
			return nil, fmt.Errorf("unexpected UCI response: %w", err)
		}
	}
	records := make([]SignalQualityRecord, 0, len(sections))
	for id, raw := range sections {
		var decoded ndssRawSignalQualityRecord
		// A malformed individual section is treated as an empty record in Rust.
		_ = ndssUnmarshal(raw, &decoded)
		var location string
		if decoded.Location != nil {
			location = *decoded.Location
		}
		records = append(records, SignalQualityRecord{
			ID: id, Location: location, Quality: decoded.Quality, Date: decoded.Date,
		})
	}
	sort.SliceStable(records, func(i, j int) bool {
		left, right := records[i].Date, records[j].Date
		if left == nil {
			return right != nil
		}
		if right == nil {
			return false
		}
		if *left == *right {
			return records[i].ID < records[j].ID
		}
		return *left < *right
	})
	return records, nil
}

// AddSignalQualityRecord saves a detection. dateMS is Unix time in milliseconds.
func (c *G5tsClient) AddSignalQualityRecord(ctx context.Context, location string, quality, dateMS int64) error {
	if strings.Contains(location, "($)") {
		return fmt.Errorf("location must not contain %q", "($)")
	}
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_add_item_signal_quality", map[string]any{
		"location": location,
		"quality":  strconv.FormatInt(quality, 10),
		"date":     strconv.FormatInt(dateMS, 10),
	}, nil); err != nil {
		return fmt.Errorf("save signal quality record: %w", err)
	}
	return nil
}

// RenameSignalQualityRecord changes only the location of a saved detection.
func (c *G5tsClient) RenameSignalQualityRecord(ctx context.Context, id, location string) error {
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_modify_item_signal_quality", map[string]any{
		"section_id": []string{id},
		"location":   location,
	}, nil); err != nil {
		return fmt.Errorf("modify signal quality record: %w", err)
	}
	return nil
}

// DeleteSignalQualityRecord deletes a saved detection by UCI section ID.
func (c *G5tsClient) DeleteSignalQualityRecord(ctx context.Context, id string) error {
	if err := c.call(ctx, "zte_nwinfo_api", "nwinfo_delete_item_signal_quality", map[string]any{
		"section_id": []string{id},
	}, nil); err != nil {
		return fmt.Errorf("delete signal quality record: %w", err)
	}
	return nil
}
