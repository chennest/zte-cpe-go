package g5ts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestShellADBAndStreamWithLocalMock(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:31337")
	if err != nil {
		t.Skipf("local shell mock TCP 31337 is unavailable: %v", err)
	}

	persistentPort := ""
	listening := false
	var mockMu sync.Mutex
	done := make(chan error, 1)
	go serveLocalShellMock(listener, done, func(script string) (string, error) {
		mockMu.Lock()
		defer mockMu.Unlock()
		switch {
		case strings.Contains(script, "printf mock-output"):
			return localShellOutput("mock-output"), nil
		case strings.Contains(script, "nv set persist.adb.tcp.port=5555; nv save; /etc/init.d/adbd restart; sleep 2"):
			persistentPort = "5555"
			listening = true
			return localShellOutput(""), nil
		case strings.Contains(script, "nv set persist.adb.tcp.port=; nv save; /etc/init.d/adbd restart; sleep 2"):
			persistentPort = ""
			listening = false
			return localShellOutput(""), nil
		case strings.Contains(script, "echo PORT=$(nv get persist.adb.tcp.port)"):
			listen := "0"
			if listening {
				listen = "1"
			}
			return localShellOutput("PORT=" + persistentPort + "\nLISTEN=" + listen), nil
		case script == "exit\n":
			return "raw-session\n", nil
		default:
			return "", fmt.Errorf("unexpected mock root script: %q", script)
		}
	})
	t.Cleanup(func() {
		_ = listener.Close()
		if err := <-done; err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("local shell mock: %v", err)
		}
	})

	client := &G5tsClient{target: "http://127.0.0.1/", session: "local-mock-only"}
	output, err := client.Shell(context.Background(), "printf mock-output")
	if err != nil {
		t.Fatal(err)
	}
	if output != "mock-output" {
		t.Fatalf("Shell() = %q", output)
	}
	if err := client.EnableADB(context.Background()); err != nil {
		t.Fatal(err)
	}
	mockMu.Lock()
	enabledPort, enabledListening := persistentPort, listening
	mockMu.Unlock()
	if enabledPort != "5555" || !enabledListening {
		t.Fatalf("EnableADB mock state = port %q, listening %v", enabledPort, enabledListening)
	}
	if err := client.DisableADB(context.Background()); err != nil {
		t.Fatal(err)
	}
	mockMu.Lock()
	disabledPort, disabledListening := persistentPort, listening
	mockMu.Unlock()
	if disabledPort != "" || disabledListening {
		t.Fatalf("DisableADB mock state = port %q, listening %v", disabledPort, disabledListening)
	}

	stream, err := client.ShellStream(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(stream, "exit\n"); err != nil {
		_ = stream.Close()
		t.Fatal(err)
	}
	raw, err := io.ReadAll(stream)
	if err != nil {
		_ = stream.Close()
		t.Fatal(err)
	}
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if string(raw) != "raw-session\n" {
		t.Fatalf("ShellStream() = %q", raw)
	}
}

func localShellOutput(output string) string {
	lines := commandOutputBegin
	if output != "" {
		lines += "\n" + output
	}
	lines += "\n" + commandOutputEnd
	return "BusyBox v1.36.1 local mock\n/ # " + lines + "\n"
}

func serveLocalShellMock(listener net.Listener, done chan<- error, handler func(string) (string, error)) {
	for {
		connection, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		if err := connection.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			_ = connection.Close()
			done <- err
			return
		}
		script, err := readLocalMockScript(connection)
		if err != nil {
			_ = connection.Close()
			done <- err
			return
		}
		if script != "" { // Empty means the availability probe opened and closed.
			output, err := handler(script)
			if err == nil {
				_, err = io.WriteString(connection, output)
			}
			if closeErr := connection.Close(); err == nil {
				err = closeErr
			}
			if err != nil {
				done <- err
				return
			}
		} else if err := connection.Close(); err != nil {
			done <- err
			return
		}
	}
}

func readLocalMockScript(connection net.Conn) (string, error) {
	buffer := make([]byte, 0, 4096)
	for {
		chunk := make([]byte, 1024)
		read, err := connection.Read(chunk)
		buffer = append(buffer, chunk[:read]...)
		if err != nil {
			if errors.Is(err, io.EOF) {
				if len(buffer) == 0 {
					return "", nil
				}
				return string(buffer), nil
			}
			return "", err
		}
		if strings.HasSuffix(string(buffer), "\nexit\n") || string(buffer) == "exit\n" {
			return string(buffer), nil
		}
	}
}
