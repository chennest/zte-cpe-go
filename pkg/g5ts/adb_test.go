package g5ts

import (
	"strings"
	"testing"
)

func TestParseADBStatus(t *testing.T) {
	status, err := parseADBStatus("PORT=5555\nLISTEN=1\n")
	if err != nil {
		t.Fatal(err)
	}
	if status.Port == nil || *status.Port != 5555 || !status.Listening {
		t.Fatalf("enabled status = %#v", status)
	}

	status, err = parseADBStatus("PORT=\r\nLISTEN=0\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if status.Port != nil || status.Listening {
		t.Fatalf("disabled status = %#v", status)
	}

	status, err = parseADBStatus("unrelated output\n")
	if err != nil {
		t.Fatal(err)
	}
	if status.Port != nil || status.Listening {
		t.Fatalf("missing values should retain defaults: %#v", status)
	}
}

func TestParseADBStatusRejectsInvalidPort(t *testing.T) {
	for _, output := range []string{"PORT=abc\n", "PORT=-1\n", "PORT=65536\n"} {
		if _, err := parseADBStatus(output); err == nil {
			t.Fatalf("invalid port in %q accepted", output)
		}
	}
}

func TestADBCommandsPersistAndClearNV(t *testing.T) {
	enable := adbSetCommand("persist.adb.tcp.port=5555")
	if enable != "nv set persist.adb.tcp.port=5555; nv save; /etc/init.d/adbd restart; sleep 2" {
		t.Fatalf("enable command = %q", enable)
	}
	disable := adbSetCommand("persist.adb.tcp.port=")
	if disable != "nv set persist.adb.tcp.port=; nv save; /etc/init.d/adbd restart; sleep 2" {
		t.Fatalf("disable command = %q", disable)
	}
	for _, command := range []string{enable, disable} {
		if !strings.Contains(command, "nv save") || !strings.Contains(command, "/etc/init.d/adbd restart") {
			t.Fatalf("NV persistence/restart missing from %q", command)
		}
	}
}
