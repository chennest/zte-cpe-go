package g5ts

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIncludeWithCommandTransport(t *testing.T) {
	original := []byte("#!/bin/sh\niptables -A INPUT -j ACCEPT\n")
	got, err := includeWithCommandTransport(original)
	if err != nil {
		t.Fatal(err)
	}
	want := "#!/bin/sh\n" + commandTransport + "iptables -A INPUT -j ACCEPT\n"
	if string(got) != want {
		t.Fatalf("include =\n%s\nwant:\n%s", got, want)
	}

	marked := []byte("#!/bin/sh\n# init hook\ncustom\n")
	got, err = includeWithCommandTransport(marked)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, marked) {
		t.Fatalf("marked include changed: %q", got)
	}
	got[0] = 'X'
	if marked[0] != '#' {
		t.Fatal("idempotent include aliases the original buffer")
	}

	for _, invalid := range [][]byte{[]byte("not a shell script\n"), []byte("#!/bin/sh")} {
		if _, err := includeWithCommandTransport(invalid); err == nil {
			t.Fatalf("invalid include %q accepted", invalid)
		}
	}
}

func TestCleanAndExtractCommandOutput(t *testing.T) {
	output := "BusyBox v1.36.1 built-in shell (ash)\r\n" +
		"/ # / # echo " + commandOutputBegin + "\r\n" +
		commandOutputBegin + "\r\n" +
		"first line\r\n" +
		"  \n" +
		"/ # second line\n" +
		commandOutputEnd + "\n" +
		"/ # exit\n"
	clean := cleanCommandOutput(output)
	if strings.Contains(clean, "BusyBox") || strings.Contains(clean, "/ # ") {
		t.Fatalf("clean output retains prompts/banner: %q", clean)
	}
	got, err := extractCommandOutput(output)
	if err != nil {
		t.Fatal(err)
	}
	if got != "first line\nsecond line" {
		t.Fatalf("extractCommandOutput() = %q", got)
	}
	if _, err := extractCommandOutput("no markers\n"); err == nil {
		t.Fatal("missing markers accepted")
	}
	if _, err := extractCommandOutput(commandOutputBegin + "\nonly start\n"); err == nil {
		t.Fatal("missing end marker accepted")
	}
}

func TestCGIRequestsWithMultipartMock(t *testing.T) {
	binaryDownload := []byte{0, 1, '\r', '\n', 0xff}
	var uploadSeen bool
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Referer() != server.URL+"/" {
			t.Errorf("CGI Referer = %q", r.Referer())
		}
		switch r.RequestURI {
		case "/cgi-bin%2fcgi-exec":
			if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
				t.Errorf("exec method/content type = %s %q", r.Method, r.Header.Get("Content-Type"))
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			if r.Form.Get("sessionid") != "mock-session" || r.Form.Get("command") != "printf 'a b'" || r.Form.Get("stderr") != "1" {
				t.Errorf("exec form = %#v", r.Form)
			}
			_, _ = io.WriteString(w, "executed")
		case "/cgi-bin%2fcgi-download":
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			if r.Form.Get("sessionid") != "mock-session" || r.Form.Get("path") != firewallIncludePath {
				t.Errorf("download form = %#v", r.Form)
			}
			_, _ = w.Write(binaryDownload)
		case "/cgi-bin%2fcgi-upload":
			uploadSeen = true
			assertCGIMultipart(t, r)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "unexpected path "+r.RequestURI, http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := &G5tsClient{target: server.URL + "/", client: server.Client(), session: "mock-session"}

	output, err := client.cgiExec(context.Background(), "printf 'a b'")
	if err != nil {
		t.Fatal(err)
	}
	if output != "executed" {
		t.Fatalf("cgiExec() = %q", output)
	}
	downloaded, err := client.cgiDownload(context.Background(), firewallIncludePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(downloaded, binaryDownload) {
		t.Fatalf("cgiDownload() = %v", downloaded)
	}
	binaryUpload := []byte{'a', 0, '\r', '\n', '-', '-', 0xfe}
	if err := client.cgiUpload(context.Background(), binaryUpload); err != nil {
		t.Fatal(err)
	}
	if !uploadSeen {
		t.Fatal("upload endpoint was not called")
	}
}

func assertCGIMultipart(t *testing.T, r *http.Request) {
	t.Helper()
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data; boundary=") {
		t.Errorf("upload content type = %q", r.Header.Get("Content-Type"))
		return
	}
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		t.Errorf("ParseMultipartForm: %v", err)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if r.FormValue("sessionid") != "mock-session" || r.FormValue("filename") != cgiUploadPath {
		t.Errorf("multipart values = %#v", r.MultipartForm.Value)
	}
	file, header, err := r.FormFile("filedata")
	if err != nil {
		t.Errorf("FormFile: %v", err)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		t.Errorf("read multipart file: %v", err)
	}
	want := []byte{'a', 0, '\r', '\n', '-', '-', 0xfe}
	if header.Filename != "f" || !bytes.Equal(data, want) {
		t.Errorf("multipart file name/data = %q %v", header.Filename, data)
	}
}

func TestCGIHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "denied", http.StatusForbidden)
	}))
	defer server.Close()
	client := &G5tsClient{target: server.URL + "/", client: server.Client(), session: "mock-session"}
	if _, err := client.cgiExec(context.Background(), "id"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("cgiExec HTTP error = %v", err)
	}
}
