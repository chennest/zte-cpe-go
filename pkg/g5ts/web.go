package g5ts

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

type WebInfo struct {
	LoginUbusRPCSession    *string                    `json:"login_ubus_rpc_session"`
	WebLocalAddr           *string                    `json:"web_local_addr"`
	WebRemoteAddr          *string                    `json:"web_remote_addr"`
	LoginUserIP            *string                    `json:"login_user_ip"`
	LoginFailNum           *int64                     `json:"login_fail_num"`
	LoginFailLockTimeMark  *int64                     `json:"login_fail_lock_time_mark"`
	LoginFailLockLeftTime  *int64                     `json:"login_fail_lock_lefttime"`
	LoginTimeMark          *int64                     `json:"login_time_mark"`
	LoginTimeoutLeftTime   *int64                     `json:"login_timeout_lefttime"`
	DeveloperOptionLogInfo *bool                      `json:"developer_option_loginfo"`
	ZTEWebSault            *string                    `json:"zte_web_sault"`
	ZTEWebToken            *string                    `json:"zte_web_token"`
	WebRestore             *bool                      `json:"web_restore"`
	WebFactoryMod          *bool                      `json:"web_factory_mod"`
	MaintenancePageLogInfo *bool                      `json:"maintenance_page_loginfo"`
	LoginCurrentUser       *string                    `json:"login_current_user"`
	Extra                  map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WebInfo) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WebInfo) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WebLanguage struct {
	WebLanguage        *string                    `json:"web_language"`
	WebLanguageSetFlag *bool                      `json:"web_language_set_flag"`
	Extra              map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WebLanguage) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WebLanguage) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WebPrivacyReadFlag struct {
	PrivacyReadFlag *bool                      `json:"privacy_read_flag"`
	Extra           map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WebPrivacyReadFlag) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func (v WebPrivacyReadFlag) MarshalJSON() ([]byte, error)     { return marshalPortObject(v) }

type WebQuickSettingsInitFlag struct {
	QuickSettingsInitFlag *bool                      `json:"quick_settings_init_flag"`
	Extra                 map[string]json.RawMessage `json:"-" g5ts:"inline"`
}

func (v *WebQuickSettingsInitFlag) UnmarshalJSON(data []byte) error {
	return unmarshalPortObject(data, v)
}
func (v WebQuickSettingsInitFlag) MarshalJSON() ([]byte, error) { return marshalPortObject(v) }

type OldPasswordEncoding string

const (
	OldPasswordBase64         OldPasswordEncoding = "base64"
	OldPasswordSHA256OfBase64 OldPasswordEncoding = "sha256_of_base64"
	OldPasswordSHA256         OldPasswordEncoding = "sha256"
)

func sha256Upper(value string) string { return fmt.Sprintf("%X", sha256.Sum256([]byte(value))) }
func (e OldPasswordEncoding) Encode(password string) string {
	switch e {
	case OldPasswordBase64:
		return base64.StdEncoding.EncodeToString([]byte(password))
	case OldPasswordSHA256OfBase64:
		return sha256Upper(base64.StdEncoding.EncodeToString([]byte(password)))
	default:
		return sha256Upper(password) // zero value is the G5TS default, as in Rust.
	}
}

type webResultField struct {
	Result *string `json:"result"`
}

func (v *webResultField) UnmarshalJSON(data []byte) error { return unmarshalPortObject(data, v) }
func checkWebResult(result *webResultField, what string) error {
	if result.Result == nil || *result.Result == "0" || *result.Result == "success" {
		return nil
	}
	return fmt.Errorf("%s rejected by the router (result %s)", what, *result.Result)
}
func (c *G5tsClient) ChangeWebPassword(ctx context.Context, oldPassword, newPassword string) error {
	newCiphertext, err := c.encrypt(newPassword)
	if err != nil {
		return err
	}
	var response webResultField
	command := &WebChangePasswordCommand{PasswordNew: newCiphertext, PasswordOld: OldPasswordSHA256.Encode(oldPassword)}
	if err := callPortCommand(ctx, c, command, &response); err != nil {
		return fmt.Errorf("failed to change web password: %w", err)
	}
	return checkWebResult(&response, "password change")
}
func (c *G5tsClient) DeveloperOptionsLogin(ctx context.Context, password string) error {
	var salt struct {
		ZTEWebSault *string `json:"zte_web_sault"`
	}
	if err := callPortCommand(ctx, c, &LoginInfoCommand{}, &salt); err != nil {
		return fmt.Errorf("failed to get login salt: %w", err)
	}
	if salt.ZTEWebSault == nil {
		return errors.New("failed to get login salt: zte_web_sault is missing")
	}
	var response webResultField
	command := &WebDeveloperOptionLoginCommand{Password: g5tsPasswordHash(password, *salt.ZTEWebSault)}
	if err := callPortCommand(ctx, c, command, &response); err != nil {
		return fmt.Errorf("failed to log in to developer options: %w", err)
	}
	if response.Result == nil || *response.Result != "0" {
		return errors.New("developer options login failed (wrong password?)")
	}
	return nil
}
func (c *G5tsClient) WebInfo(ctx context.Context) (WebInfo, error) {
	var out WebInfo
	if err := callPortCommand(ctx, c, &WebInfoCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get web info: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) WebLanguage(ctx context.Context) (WebLanguage, error) {
	var out WebLanguage
	if err := callPortCommand(ctx, c, &WebLanguageGetCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get web language: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) SetWebLanguage(ctx context.Context, language string) error {
	if err := callPortCommand(ctx, c, &WebLanguageSetCommand{WebLanguage: language}, nil); err != nil {
		return fmt.Errorf("failed to set web language: %w", err)
	}
	return nil
}
func (c *G5tsClient) WebPrivacyReadFlag(ctx context.Context) (WebPrivacyReadFlag, error) {
	var out WebPrivacyReadFlag
	if err := callPortCommand(ctx, c, &WebPrivacyReadFlagGetCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get privacy read flag: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) SetWebPrivacyReadFlag(ctx context.Context, read bool) error {
	if err := callPortCommand(ctx, c, &WebPrivacyReadFlagSetCommand{PrivacyReadFlag: read}, nil); err != nil {
		return fmt.Errorf("failed to set privacy read flag: %w", err)
	}
	return nil
}
func (c *G5tsClient) WebQuickSettingsInitFlag(ctx context.Context) (WebQuickSettingsInitFlag, error) {
	var out WebQuickSettingsInitFlag
	if err := callPortCommand(ctx, c, &WebQuickSettingsInitFlagGetCommand{}, &out); err != nil {
		return out, fmt.Errorf("failed to get quick settings flag: %w", err)
	}
	return out, nil
}
func (c *G5tsClient) FinishQuickSettings(ctx context.Context, newPassword *string) error {
	var encrypted *string
	if newPassword != nil && *newPassword != "" {
		password, err := c.encrypt(*newPassword)
		if err != nil {
			return err
		}
		encrypted = portPtr(password)
	}
	command := &WebQuickSettingsInitFlagSetCommand{QuickSettingsInitFlag: true, Password: encrypted}
	if err := callPortCommand(ctx, c, command, nil); err != nil {
		return fmt.Errorf("failed to set quick settings flag: %w", err)
	}
	return nil
}
