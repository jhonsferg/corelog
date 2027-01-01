package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func newTestServer(t *testing.T, tools ...Tool) *Server {
	t.Helper()
	srv, err := NewServer(ServerInfo{Name: "corelog", Version: "test", Instructions: "use wisely"}, tools, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv
}

// exchange sends the given input lines and returns the response lines.
func exchange(t *testing.T, srv *Server, input string) []string {
	t.Helper()
	var out bytes.Buffer
	if err := srv.Serve(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

type decoded struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func decode(t *testing.T, line string) decoded {
	t.Helper()
	var d decoded
	if err := json.Unmarshal([]byte(line), &d); err != nil {
		t.Fatalf("response is not JSON: %q: %v", line, err)
	}
	if d.JSONRPC != "2.0" {
		t.Fatalf("jsonrpc = %q in %s", d.JSONRPC, line)
	}
	return d
}

func TestInitializeNegotiatesVersion(t *testing.T) {
	srv := newTestServer(t)
	tests := map[string]string{
		"2025-06-18": "2025-06-18",
		"2025-03-26": "2025-03-26",
		"2099-01-01": LatestProtocolVersion,
		"":           LatestProtocolVersion,
	}
	for asked, want := range tests {
		req := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + asked + `"}}`
		lines := exchange(t, srv, req+"\n")
		if len(lines) != 1 {
			t.Fatalf("initialize(%q) produced %d lines", asked, len(lines))
		}
		d := decode(t, lines[0])
		var res struct {
			ProtocolVersion string `json:"protocolVersion"`
			Capabilities    struct {
				Tools map[string]any `json:"tools"`
			} `json:"capabilities"`
			ServerInfo struct {
				Name string `json:"name"`
			} `json:"serverInfo"`
		}
		if err := json.Unmarshal(d.Result, &res); err != nil {
			t.Fatalf("decode result: %v", err)
		}
		if res.ProtocolVersion != want {
			t.Fatalf("initialize(%q) version = %q, want %q", asked, res.ProtocolVersion, want)
		}
		if res.Capabilities.Tools == nil || res.ServerInfo.Name != "corelog" {
			t.Fatalf("unexpected initialize result: %s", d.Result)
		}
		if string(d.ID) != "1" {
			t.Fatalf("id = %s, want 1", d.ID)
		}
	}
}

func TestNotificationsGetNoReply(t *testing.T) {
	srv := newTestServer(t)
	lines := exchange(t, srv, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"+
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`+"\n")
	if len(lines) != 0 {
		t.Fatalf("notifications produced replies: %v", lines)
	}
}

func TestPingAndUnknownMethod(t *testing.T) {
	srv := newTestServer(t)
	lines := exchange(t, srv,
		`{"jsonrpc":"2.0","id":"a","method":"ping"}`+"\n"+
			`{"jsonrpc":"2.0","id":2,"method":"resources/list"}`+"\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines", len(lines))
	}
	ping := decode(t, lines[0])
	if string(ping.ID) != `"a"` || string(ping.Result) != "{}" || ping.Error != nil {
		t.Fatalf("ping reply = %s", lines[0])
	}
	missing := decode(t, lines[1])
	if missing.Error == nil || missing.Error.Code != CodeMethodNotFound {
		t.Fatalf("unknown method reply = %s", lines[1])
	}
}

func TestParseAndInvalidRequests(t *testing.T) {
	srv := newTestServer(t)
	lines := exchange(t, srv,
		"{not json\n"+
			`{"jsonrpc":"1.0","id":3,"method":"ping"}`+"\n"+
			`{"jsonrpc":"2.0","id":4}`+"\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines: %v", len(lines), lines)
	}
	if d := decode(t, lines[0]); d.Error == nil || d.Error.Code != CodeParseError || string(d.ID) != "null" {
		t.Fatalf("parse error reply = %s", lines[0])
	}
	if d := decode(t, lines[1]); d.Error == nil || d.Error.Code != CodeInvalidRequest || string(d.ID) != "3" {
		t.Fatalf("bad version reply = %s", lines[1])
	}
	if d := decode(t, lines[2]); d.Error == nil || d.Error.Code != CodeInvalidRequest {
		t.Fatalf("missing method reply = %s", lines[2])
	}
}

func TestBatchRequests(t *testing.T) {
	srv := newTestServer(t)
	lines := exchange(t, srv, `[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","method":"notifications/initialized"}]`+"\n")
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "[") || !strings.HasSuffix(lines[0], "]") {
		t.Fatalf("batch reply = %v", lines)
	}
	var replies []decoded
	if err := json.Unmarshal([]byte(lines[0]), &replies); err != nil || len(replies) != 1 {
		t.Fatalf("batch reply shape: %s (%v)", lines[0], err)
	}

	empty := exchange(t, srv, "[]\n")
	if len(empty) != 1 || decode(t, empty[0]).Error == nil {
		t.Fatalf("empty batch reply = %v", empty)
	}
	onlyNotification := exchange(t, srv, `[{"jsonrpc":"2.0","method":"notifications/initialized"}]`+"\n")
	if len(onlyNotification) != 0 {
		t.Fatalf("notification-only batch replied: %v", onlyNotification)
	}
}

func TestToolsListAndCall(t *testing.T) {
	echo := Tool{
		Name:        "echo",
		Description: "Echoes the text argument",
		InputSchema: map[string]any{"type": "object"},
		Call: func(_ context.Context, args json.RawMessage) (string, error) {
			var a struct {
				Text string `json:"text"`
			}
			if err := json.Unmarshal(args, &a); err != nil {
				return "", err
			}
			if a.Text == "fail" {
				return "", errors.New("asked to fail")
			}
			return "echo: " + a.Text, nil
		},
	}
	boom := Tool{
		Name:        "boom",
		Description: "Panics",
		InputSchema: map[string]any{"type": "object"},
		Call: func(context.Context, json.RawMessage) (string, error) {
			panic("bad state")
		},
	}
	srv := newTestServer(t, echo, boom)

	lines := exchange(t, srv,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`+"\n"+
			`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hi"}}}`+"\n"+
			`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"text":"fail"}}}`+"\n"+
			`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"boom","arguments":{}}}`+"\n"+
			`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"nope"}}`+"\n"+
			`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":"bad"}`+"\n")
	if len(lines) != 6 {
		t.Fatalf("got %d lines: %v", len(lines), lines)
	}

	var list struct {
		Tools []struct {
			Name        string         `json:"name"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(decode(t, lines[0]).Result, &list); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	if len(list.Tools) != 2 || list.Tools[0].Name != "echo" || list.Tools[0].InputSchema["type"] != "object" {
		t.Fatalf("tools/list = %s", lines[0])
	}

	ok := callResult(t, lines[1])
	if ok.IsError || len(ok.Content) != 1 || ok.Content[0].Text != "echo: hi" {
		t.Fatalf("successful call = %s", lines[1])
	}
	failed := callResult(t, lines[2])
	if !failed.IsError || failed.Content[0].Text != "asked to fail" {
		t.Fatalf("tool error should be an isError result: %s", lines[2])
	}
	panicked := callResult(t, lines[3])
	if !panicked.IsError || strings.Contains(lines[3], "bad state") {
		t.Fatalf("panic should become a safe tool error: %s", lines[3])
	}
	if d := decode(t, lines[4]); d.Error == nil || d.Error.Code != CodeInvalidParams {
		t.Fatalf("unknown tool should be a protocol error: %s", lines[4])
	}
	if d := decode(t, lines[5]); d.Error == nil || d.Error.Code != CodeInvalidParams {
		t.Fatalf("malformed params should be a protocol error: %s", lines[5])
	}
}

type callRes struct {
	IsError bool `json:"isError"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

func callResult(t *testing.T, line string) callRes {
	t.Helper()
	var r callRes
	if err := json.Unmarshal(decode(t, line).Result, &r); err != nil {
		t.Fatalf("decode tool result: %v in %s", err, line)
	}
	return r
}

func TestNewServerRejectsBadTools(t *testing.T) {
	if _, err := NewServer(ServerInfo{}, []Tool{{Name: "", Call: nil}}, nil); err == nil {
		t.Fatal("tool without name or Call accepted")
	}
	call := func(context.Context, json.RawMessage) (string, error) { return "", nil }
	if _, err := NewServer(ServerInfo{}, []Tool{{Name: "a", Call: call}, {Name: "a", Call: call}}, nil); err == nil {
		t.Fatal("duplicate tool names accepted")
	}
}
