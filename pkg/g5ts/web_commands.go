package g5ts

// Web UI account, language and first-run requests.

type WebChangePasswordCommand struct {
	PasswordNew string `json:"password_new"`
	PasswordOld string `json:"password_old"`
}

func (*WebChangePasswordCommand) Module() string      { return "zwrt_web" }
func (*WebChangePasswordCommand) Method() string      { return "web_change_password" }
func (*WebChangePasswordCommand) Authenticated() bool { return true }

type WebDeveloperOptionLoginCommand struct {
	Password string `json:"password"`
}

func (*WebDeveloperOptionLoginCommand) Module() string      { return "zwrt_web" }
func (*WebDeveloperOptionLoginCommand) Method() string      { return "web_developer_option_login" }
func (*WebDeveloperOptionLoginCommand) Authenticated() bool { return true }

type WebInfoCommand struct{}

func (*WebInfoCommand) Module() string      { return "zwrt_web" }
func (*WebInfoCommand) Method() string      { return "web_info" }
func (*WebInfoCommand) Authenticated() bool { return true }

type WebLanguageGetCommand struct{}

func (*WebLanguageGetCommand) Module() string      { return "zwrt_web" }
func (*WebLanguageGetCommand) Method() string      { return "web_language_get" }
func (*WebLanguageGetCommand) Authenticated() bool { return true }

type WebLanguageSetCommand struct {
	WebLanguage string `json:"web_language"`
}

func (*WebLanguageSetCommand) Module() string      { return "zwrt_web" }
func (*WebLanguageSetCommand) Method() string      { return "web_language_set" }
func (*WebLanguageSetCommand) Authenticated() bool { return true }

type WebPrivacyReadFlagGetCommand struct{}

func (*WebPrivacyReadFlagGetCommand) Module() string      { return "zwrt_web" }
func (*WebPrivacyReadFlagGetCommand) Method() string      { return "web_privacy_read_flag_get" }
func (*WebPrivacyReadFlagGetCommand) Authenticated() bool { return true }

type WebPrivacyReadFlagSetCommand struct {
	PrivacyReadFlag bool `json:"privacy_read_flag" g5ts:"boolstr"`
}

func (*WebPrivacyReadFlagSetCommand) Module() string                { return "zwrt_web" }
func (*WebPrivacyReadFlagSetCommand) Method() string                { return "web_privacy_read_flag_set" }
func (*WebPrivacyReadFlagSetCommand) Authenticated() bool           { return true }
func (c WebPrivacyReadFlagSetCommand) MarshalJSON() ([]byte, error) { return marshalPortObject(c) }

type WebQuickSettingsInitFlagGetCommand struct{}

func (*WebQuickSettingsInitFlagGetCommand) Module() string      { return "zwrt_web" }
func (*WebQuickSettingsInitFlagGetCommand) Method() string      { return "web_quick_settings_init_flag_get" }
func (*WebQuickSettingsInitFlagGetCommand) Authenticated() bool { return true }

type WebQuickSettingsInitFlagSetCommand struct {
	QuickSettingsInitFlag bool    `json:"quick_settings_init_flag" g5ts:"boolstr"`
	Password              *string `json:"password,omitempty"`
}

func (*WebQuickSettingsInitFlagSetCommand) Module() string      { return "zwrt_web" }
func (*WebQuickSettingsInitFlagSetCommand) Method() string      { return "web_quick_settings_init_flag_set" }
func (*WebQuickSettingsInitFlagSetCommand) Authenticated() bool { return true }
func (c WebQuickSettingsInitFlagSetCommand) MarshalJSON() ([]byte, error) {
	return marshalPortObject(c)
}
