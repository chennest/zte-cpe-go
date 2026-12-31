package g5ts

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAPNCommandsMatchFirmware(t *testing.T) {
	tests := []struct {
		name   string
		cmd    UbusCommand
		method string
		args   string
	}{
		{name: "get mode", cmd: &GetApnModeCommand{}, method: "get_apn_mode", args: `{}`},
		{name: "set mode", cmd: &SetApnModeCommand{ApnMode: 1}, method: "set_apn_mode", args: `{"apn_mode":1}`},
		{name: "manual list", cmd: &GetManuApnListCommand{}, method: "getManuApnList", args: `{}`},
		{name: "auto list", cmd: &GetAutoApnListCommand{}, method: "getAutoApnList", args: `{}`},
		{name: "at default CID", cmd: NewGetApnAtCidCommand(), method: "getApnAtCid", args: `{"cid":1}`},
		{
			name: "edit",
			cmd: &EditManuApnCommand{
				ProfileName: "Test", PDPType: 3, APN: "internet", PPPAuthMode: 1,
				Username: "user", Password: "enc", ProfileID: "manu1",
			},
			method: "modifyManuApn",
			args:   `{"profilename":"Test","pdpType":3,"wanapn":"internet","pppAuthMode":1,"username":"user","password":"enc","profileId":"manu1"}`,
		},
		{
			name: "add",
			cmd: &AddManuApnCommand{
				ProfileName: "Test", PDPType: 1, APN: "internet", PPPAuthMode: 0,
				Username: "", Password: "enc",
			},
			method: "addManuApn",
			args:   `{"profilename":"Test","pdpType":1,"wanapn":"internet","pppAuthMode":0,"username":"","password":"enc"}`,
		},
		{name: "delete", cmd: &DeleteManuApnCommand{ProfileID: "manu2"}, method: "delete_manu_apn", args: `{"profileId":"manu2"}`},
		{name: "enable", cmd: &EnableManuApnCommand{ProfileID: "manu2"}, method: "enable_manu_apn_id", args: `{"profileId":"manu2"}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.cmd.Module() != "zwrt_apn_object" {
				t.Fatalf("Module() = %q", test.cmd.Module())
			}
			if test.cmd.Method() != test.method {
				t.Fatalf("Method() = %q, want %q", test.cmd.Method(), test.method)
			}
			if !test.cmd.Authenticated() {
				t.Fatal("APN command unexpectedly unauthenticated")
			}
			encoded, err := json.Marshal(test.cmd)
			if err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := json.Unmarshal(encoded, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(test.args), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("args = %s, want %s", encoded, test.args)
			}
		})
	}
}
