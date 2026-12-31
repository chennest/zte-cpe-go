package g5ts

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestDDNSRustParsingAndCommandSamples(t *testing.T) {
	var raw flqdRawDDNS
	if err := json.Unmarshal([]byte(`{
		"enable":0, "accout":"ENCRYPTED==", "password":"", "mode":"auto", "service":"",
		"domain":"", "hash":"", "status":"not_registered",
		"providers":["no-ip.com","zoneedit.com","dyndns.org","freedns.afraid.org"]
	}`), &raw); err != nil {
		t.Fatal(err)
	}
	if raw.Enable == nil || *raw.Enable || flqdStringValue(raw.Account) != "ENCRYPTED==" || len(raw.Providers) != 4 || flqdStringValue(raw.Status) != "not_registered" {
		t.Fatalf("unexpected raw DDNS response: %#v", raw)
	}
	get := &RouterGetDDNSCommand{}
	if get.Module() != "zwrt_router.api" || get.Method() != "router_get_ddns" {
		t.Fatal("unexpected DDNS get command")
	}
	flqdAssertJSON(t, flqdMarshalCommand(t, get), []byte(`{}`))
	set := &RouterSetDDNSCommand{}
	flqdAssertJSON(t, flqdMarshalCommand(t, set), []byte(`{"enable":0}`))
	set = &RouterSetDDNSCommand{Enable: 1, Account: flqdStringPointer("enc-a"), Password: flqdStringPointer("enc-p"), Mode: flqdStringPointer("auto"), Service: flqdStringPointer("freedns.afraid.org"), Domain: flqdStringPointer("x.example.org"), Hash: flqdStringPointer("h")}
	flqdAssertJSON(t, flqdMarshalCommand(t, set), []byte(`{"enable":1,"accout":"enc-a","password":"enc-p","mode":"auto","service":"freedns.afraid.org","domain":"x.example.org","hash":"h"}`))
}

func TestDDNSEncryptionDisableAndHashSemantics(t *testing.T) {
	var encryptedAccount, encryptedPassword string
	client, mock := newFlqdTestRouter(t, func(call flqdTestCall) any {
		return map[string]any{
			"enable": 1, "accout": encryptedAccount, "password": encryptedPassword,
			"mode": "auto", "service": "freedns.afraid.org", "domain": "x.example.org", "hash": "h",
			"status": "not_registered", "providers": []string{"freedns.afraid.org", "dyndns.org"}, "unknown": "kept",
		}
	})
	var err error
	encryptedAccount, err = flqdEncryptBase64(client, "account")
	if err != nil {
		t.Fatal(err)
	}
	encryptedPassword, err = flqdEncryptBase64(client, "password")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	info, err := client.DDNSInfo(ctx)
	if err != nil || !info.Enabled || info.Account != "account" || info.Password != "password" || info.Extra["unknown"] != "kept" {
		t.Fatalf("unexpected decrypted DDNS info: %#v, %v", info, err)
	}
	if err := client.DDNSSet(ctx, &DDNSSettings{Enabled: false, Account: "ignored", Password: "ignored"}); err != nil {
		t.Fatal(err)
	}
	enabled := &DDNSSettings{Enabled: true, Mode: "auto", Service: "freedns.afraid.org", Account: "a", Password: "p", Domain: "x.example.org", Hash: "hash"}
	if err := client.DDNSSet(ctx, enabled); err != nil {
		t.Fatal(err)
	}
	other := *enabled
	other.Service = "dyndns.org"
	if err := client.DDNSSet(ctx, &other); err != nil {
		t.Fatal(err)
	}
	calls := mock.Calls()
	flqdAssertCall(t, calls[0], "zwrt_router.api", "router_get_ddns", `{}`)
	flqdAssertCall(t, calls[1], "zwrt_router.api", "router_set_ddns", `{"enable":0}`)
	assertEnabledPayload := func(call flqdTestCall, provider string, hashIncluded bool) {
		var args map[string]any
		_ = json.Unmarshal(call.Args, &args)
		if args["enable"] != float64(1) || args["service"] != provider || args["mode"] != "auto" || args["domain"] != "x.example.org" {
			t.Fatalf("unexpected DDNS payload: %s", call.Args)
		}
		if _, exists := args["hash"]; exists != hashIncluded {
			t.Fatalf("hash inclusion = %v, want %v: %s", exists, hashIncluded, call.Args)
		}
		for _, key := range []string{"accout", "password"} {
			ciphertext, _ := args[key].(string)
			plain, err := client.decrypt(ciphertext)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(plain))
			if err != nil {
				t.Fatal(err)
			}
			expected := "a"
			if key == "password" {
				expected = "p"
			}
			if string(decoded) != expected {
				t.Fatalf("%s decrypted to %q, want %q", key, decoded, expected)
			}
		}
	}
	assertEnabledPayload(calls[2], "freedns.afraid.org", true)
	assertEnabledPayload(calls[3], "dyndns.org", false)
}
