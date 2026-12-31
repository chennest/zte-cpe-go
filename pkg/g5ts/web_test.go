package g5ts

import (
	"context"
	"encoding/json"
	"testing"
)

func TestWebLenientModelsAndOldPasswordEncoding(t *testing.T) {
	if got := OldPasswordSHA256.Encode("abc"); got != "BA7816BF8F01CFEA414140DE5DAE2223B00361A396177A9CB410FF61F20015AD" {
		t.Fatalf("SHA256 = %s", got)
	}
	if got := OldPasswordBase64.Encode("abc"); got != "YWJj" {
		t.Fatalf("base64 = %s", got)
	}
	encoded := base64Std("abc")
	if got := OldPasswordSHA256OfBase64.Encode("abc"); got != sha256Upper(encoded) {
		t.Fatalf("SHA256(base64) = %s", got)
	}
	var info WebInfo
	if err := json.Unmarshal([]byte(`{"login_fail_num":5,"login_timeout_lefttime":"599","developer_option_loginfo":0,"web_restore":"1","login_current_user":"admin","zte_web_sault":"SALT"}`), &info); err != nil {
		t.Fatal(err)
	}
	if info.LoginFailNum == nil || *info.LoginFailNum != 5 || info.LoginTimeoutLeftTime == nil || *info.LoginTimeoutLeftTime != 599 || info.DeveloperOptionLogInfo == nil || *info.DeveloperOptionLogInfo || info.WebRestore == nil || !*info.WebRestore {
		t.Fatalf("web info = %+v", info)
	}
	var language WebLanguage
	if err := json.Unmarshal([]byte(`{"web_language":"de","web_language_set_flag":"0"}`), &language); err != nil {
		t.Fatal(err)
	}
	if language.WebLanguageSetFlag == nil || *language.WebLanguageSetFlag {
		t.Fatalf("language = %+v", language)
	}
}

func base64Std(value string) string {
	// Keep this test independent from production helper internals.
	return "YWJj"
}

func TestWebPasswordDeveloperAndFlags(t *testing.T) {
	client, mock := newPortMockClient(t, func(call portRPCCall) any {
		switch call.Key() {
		case "zwrt_web.web_login_info":
			return map[string]any{"zte_web_sault": "SALT"}
		case "zwrt_web.web_change_password":
			return map[string]any{"result": "success"}
		case "zwrt_web.web_developer_option_login":
			return map[string]any{"result": "0"}
		case "zwrt_web.web_info":
			return map[string]any{"login_current_user": "admin", "login_fail_num": "5"}
		case "zwrt_web.web_language_get":
			return map[string]any{"web_language": "de", "web_language_set_flag": "0"}
		case "zwrt_web.web_privacy_read_flag_get":
			return map[string]any{"privacy_read_flag": "1"}
		case "zwrt_web.web_quick_settings_init_flag_get":
			return map[string]any{"quick_settings_init_flag": true}
		default:
			return map[string]any{}
		}
	})
	ctx := context.Background()
	if err := client.ChangeWebPassword(ctx, "old", "new"); err != nil {
		t.Fatal(err)
	}
	var args map[string]json.RawMessage
	if err := json.Unmarshal(mock.Last(t).Args, &args); err != nil {
		t.Fatal(err)
	}
	if string(args["password_old"]) != `"`+OldPasswordSHA256.Encode("old")+`"` {
		t.Fatalf("old password = %s", args["password_old"])
	}
	if string(args["password_new"]) == `"new"` {
		t.Fatal("new password was not encrypted")
	}
	if err := client.DeveloperOptionsLogin(ctx, "secret"); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"password":"`+g5tsPasswordHash("secret", "SALT")+`"}`)
	info, err := client.WebInfo(ctx)
	if err != nil || info.LoginCurrentUser == nil || *info.LoginCurrentUser != "admin" {
		t.Fatalf("info = %+v, %v", info, err)
	}
	if _, err := client.WebLanguage(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.SetWebLanguage(ctx, "de"); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"web_language":"de"}`)
	flag, err := client.WebPrivacyReadFlag(ctx)
	if err != nil || flag.PrivacyReadFlag == nil || !*flag.PrivacyReadFlag {
		t.Fatalf("privacy = %+v, %v", flag, err)
	}
	if err := client.SetWebPrivacyReadFlag(ctx, false); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"privacy_read_flag":"0"}`)
	if _, err := client.WebQuickSettingsInitFlag(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.FinishQuickSettings(ctx, portPtr("")); err != nil {
		t.Fatal(err)
	}
	assertPortJSON(t, mock.Last(t).Args, `{"quick_settings_init_flag":"1"}`)
	if err := client.FinishQuickSettings(ctx, portPtr("next")); err != nil {
		t.Fatal(err)
	}
	if len(mustPortEncryptedArg(t, mock.Last(t).Args, "password")) == 0 {
		t.Fatal("quick settings password missing")
	}
}
