package g5ts

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

var (
	ndssSIMLockPollInterval = time.Second
	ndssSIMLockPolls        = 20
)

// SimInfo is the response of get_sim_info. SimInfo() decrypts IMSI and MSISDN
// when the session encryption key is available, preserving ciphertext otherwise.
type SimInfo struct {
	ModemMainState *string                    `json:"modem_main_state"`
	SimStates      *string                    `json:"sim_states"`
	PINStatus      *bool                      `json:"pin_status"`
	PINNumber      *int64                     `json:"pinnumber"`
	PUKNumber      *int64                     `json:"puknumber"`
	SIMICCID       *string                    `json:"sim_iccid"`
	SIMIMSI        *string                    `json:"sim_imsi"`
	MSISDN         *string                    `json:"msisdn"`
	MDMMCC         *string                    `json:"mdm_mcc"`
	MDMMNC         *string                    `json:"mdm_mnc"`
	SPNNameData    *string                    `json:"spn_name_data"`
	SPNB1Flag      *string                    `json:"spn_b1_flag"`
	SPNB2Flag      *string                    `json:"spn_b2_flag"`
	SIMGID1        *string                    `json:"sim_gid1"`
	CurrentSIMSlot *string                    `json:"current_sim_slot"`
	WLANMACAddress *string                    `json:"wlan_mac_address"`
	Extra          map[string]json.RawMessage `json:"-"`
}

func (s *SimInfo) UnmarshalJSON(data []byte) error {
	type plain SimInfo
	return ndssUnmarshal(data, (*plain)(s))
}

// SPN decodes the service provider name from hexadecimal UTF-16 code units.
// The boolean is false when the firmware omitted or emptied spn_name_data.
func (s SimInfo) SPN() (string, bool) {
	if s.SPNNameData == nil || *s.SPNNameData == "" {
		return "", false
	}
	return DecodeSMSText(*s.SPNNameData), true
}

// WaitingForPIN reports modem_waitpin.
func (s SimInfo) WaitingForPIN() bool {
	return s.ModemMainState != nil && *s.ModemMainState == "modem_waitpin"
}

// WaitingForPUK reports modem_waitpuk.
func (s SimInfo) WaitingForPUK() bool {
	return s.ModemMainState != nil && *s.ModemMainState == "modem_waitpuk"
}

// SIMLockTrials is the response of get_simlock_available_trials.
type SIMLockTrials struct {
	Ret             *int64                     `json:"ret"`
	AvailableTrials *int64                     `json:"available_trials"`
	Extra           map[string]json.RawMessage `json:"-"`
}

func (s *SIMLockTrials) UnmarshalJSON(data []byte) error {
	type plain SIMLockTrials
	return ndssUnmarshal(data, (*plain)(s))
}

// Remaining returns the remaining network unlock attempts, or zero when the
// router could not provide SIM lock information.
func (s SIMLockTrials) Remaining() int64 {
	if s.Ret != nil && *s.Ret == 0 && s.AvailableTrials != nil {
		return *s.AvailableTrials
	}
	return 0
}

// ModemDeviceInfo is UCI zwrt_zte_mdm.device_info.
type ModemDeviceInfo struct {
	IMEI              *string                    `json:"imei"`
	Manufacturer      *string                    `json:"manufacturer"`
	ModelName         *string                    `json:"model_name"`
	WAInnerVersion    *string                    `json:"wa_inner_version"`
	IntegrateVersion  *string                    `json:"integrate_version"`
	HardwareVersion   *string                    `json:"hardware_verson"` // firmware spelling
	ModemMSN          *string                    `json:"modem_msn"`
	WAZMModuleVersion *string                    `json:"wa_zm_module_version"`
	SWDate            *string                    `json:"swdate"`
	ChipsetName       *string                    `json:"chipset_name"`
	OSVersion         *string                    `json:"os_version"`
	AMSSVersion       *string                    `json:"amss_version"`
	WLANMACAddress    *string                    `json:"wlan_mac_address"`
	Extra             map[string]json.RawMessage `json:"-"`
}

func (m *ModemDeviceInfo) UnmarshalJSON(data []byte) error {
	type plain ModemDeviceInfo
	return ndssUnmarshal(data, (*plain)(m))
}

func ndssCheckCode(name, code string) error {
	if code == "" {
		return fmt.Errorf("%s must consist of digits", name)
	}
	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return fmt.Errorf("%s must consist of digits", name)
		}
	}
	return nil
}

// SimInfo returns SIM state, decrypted IMSI/MSISDN and encoded provider information.
func (c *G5tsClient) SimInfo(ctx context.Context) (SimInfo, error) {
	var info SimInfo
	if err := c.call(ctx, "zwrt_zte_mdm.api", "get_sim_info", map[string]any{}, &info); err != nil {
		return SimInfo{}, fmt.Errorf("get SIM info: %w", err)
	}
	if info.SIMIMSI != nil {
		decrypted := c.decryptLossy(*info.SIMIMSI)
		info.SIMIMSI = &decrypted
	}
	if info.MSISDN != nil {
		decrypted := c.decryptLossy(*info.MSISDN)
		info.MSISDN = &decrypted
	}
	return info, nil
}

// EnterSIMPIN verifies a numeric PIN. The PIN is encrypted on the wire.
func (c *G5tsClient) EnterSIMPIN(ctx context.Context, pin string) error {
	if err := ndssCheckCode("PIN", pin); err != nil {
		return err
	}
	encryptedPIN, err := c.encrypt(pin)
	if err != nil {
		return fmt.Errorf("encrypt PIN: %w", err)
	}
	if err := c.call(ctx, "zwrt_zte_mdm.api", "sim_verify_pin_puk", map[string]any{
		"puk_num": "", "pin_num": encryptedPIN,
	}, nil); err != nil {
		return fmt.Errorf("verify PIN: %w", err)
	}
	return nil
}

// EnterSIMPUK verifies a numeric PUK and sets the new numeric PIN.
func (c *G5tsClient) EnterSIMPUK(ctx context.Context, puk, newPIN string) error {
	if err := ndssCheckCode("PUK", puk); err != nil {
		return err
	}
	if err := ndssCheckCode("PIN", newPIN); err != nil {
		return err
	}
	encryptedPUK, err := c.encrypt(puk)
	if err != nil {
		return fmt.Errorf("encrypt PUK: %w", err)
	}
	encryptedPIN, err := c.encrypt(newPIN)
	if err != nil {
		return fmt.Errorf("encrypt new PIN: %w", err)
	}
	if err := c.call(ctx, "zwrt_zte_mdm.api", "sim_verify_pin_puk", map[string]any{
		"puk_num": encryptedPUK, "pin_num": encryptedPIN,
	}, nil); err != nil {
		return fmt.Errorf("verify PUK: %w", err)
	}
	return nil
}

// ChangeSIMPIN replaces the current PIN with a new PIN.
func (c *G5tsClient) ChangeSIMPIN(ctx context.Context, oldPIN, newPIN string) error {
	if err := ndssCheckCode("PIN", oldPIN); err != nil {
		return err
	}
	if err := ndssCheckCode("PIN", newPIN); err != nil {
		return err
	}
	encryptedOld, err := c.encrypt(oldPIN)
	if err != nil {
		return fmt.Errorf("encrypt old PIN: %w", err)
	}
	encryptedNew, err := c.encrypt(newPIN)
	if err != nil {
		return fmt.Errorf("encrypt new PIN: %w", err)
	}
	if err := c.call(ctx, "zwrt_zte_mdm.api", "sim_change_pin", map[string]any{
		"pin_num": encryptedOld, "new_pin_num": encryptedNew,
	}, nil); err != nil {
		return fmt.Errorf("change PIN: %w", err)
	}
	return nil
}

// SetSIMPINRequired enables or disables the SIM PIN request.
func (c *G5tsClient) SetSIMPINRequired(ctx context.Context, required bool, pin string) error {
	if err := ndssCheckCode("PIN", pin); err != nil {
		return err
	}
	encryptedPIN, err := c.encrypt(pin)
	if err != nil {
		return fmt.Errorf("encrypt PIN: %w", err)
	}
	if err := c.call(ctx, "zwrt_zte_mdm.api", "sim_change_pin_mode", map[string]any{
		"pin_num_m": encryptedPIN, "pin_mode": ndssZeroOne(required),
	}, nil); err != nil {
		return fmt.Errorf("change PIN mode: %w", err)
	}
	return nil
}

// SIMLockTrials returns network unlock retry information.
func (c *G5tsClient) SIMLockTrials(ctx context.Context) (SIMLockTrials, error) {
	var trials SIMLockTrials
	if err := c.call(ctx, "zwrt_zte_mdm.api", "get_simlock_available_trials", map[string]any{}, &trials); err != nil {
		return SIMLockTrials{}, fmt.Errorf("get SIM lock attempts: %w", err)
	}
	return trials, nil
}

// UnlockSIMLock submits an NCK and polls up to 21 times until the modem leaves
// modem_imsi_waitnck. The NCK itself is not encrypted by the firmware API.
func (c *G5tsClient) UnlockSIMLock(ctx context.Context, nck string) error {
	if err := ndssCheckCode("unlock code", nck); err != nil {
		return err
	}
	var response struct {
		Ret json.RawMessage `json:"ret"`
	}
	if err := c.call(ctx, "zwrt_zte_mdm.api", "set_simlock_nck", map[string]any{
		"nck": nck,
	}, &response); err != nil {
		return fmt.Errorf("send unlock code: %w", err)
	}
	ret, ok := ndssJSONInt64(response.Ret)
	if !ok || ret != 0 {
		return fmt.Errorf("router rejected the unlock code (ret %s)", ndssRawOptionalInt(response.Ret))
	}
	for i := 0; i <= ndssSIMLockPolls; i++ {
		if err := ndssSleep(ctx, ndssSIMLockPollInterval); err != nil {
			return err
		}
		info, err := c.SimInfo(ctx)
		if err != nil {
			return err
		}
		if info.ModemMainState == nil || *info.ModemMainState != "modem_imsi_waitnck" {
			return nil
		}
	}
	return fmt.Errorf("SIM is still network locked")
}

func ndssRawOptionalInt(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return "unknown"
	}
	return string(raw)
}

// ModemDeviceInfo returns IMEI, model, hardware and modem firmware versions.
func (c *G5tsClient) ModemDeviceInfo(ctx context.Context) (ModemDeviceInfo, error) {
	var info ModemDeviceInfo
	if err := ndssUCISection(ctx, c, "zwrt_zte_mdm", "device_info", &info); err != nil {
		return ModemDeviceInfo{}, fmt.Errorf("get modem device info: %w", err)
	}
	return info, nil
}
