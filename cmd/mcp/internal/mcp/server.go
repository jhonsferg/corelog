// Package mcp implements the part of the Model Context Protocol that a tools-only server needs: the stdio transport
// (one JSON-RPC message per line), the lifecycle (initialize, notifications/initialized) and the tools methods.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"slices"
)

// LatestProtocolVersion is the newest revision this server speaks. Clients asking for an older supported revision
// get that one back; any other request gets this value, as the specification requires.
const LatestProtocolVersion = "2025-06-18"

// supportedVersions lists the revisions whose behaviour this server implements. The only differences it relies on
// are that 2025-03-26 allows JSON-RPC batches; batches are accepted in both revisions.
var supportedVersions = []string{"2025-06-18", "2025-03-26"}

// MaxMessageBytes is the largest single incoming message (one line). Longer lines end the session.
const MaxMessageBytes = 4 << 20

// JSON-RPC 2.0 error codes.
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
)

// Tool is one callable tool. Call returns the text of a successful result; a non-nil error becomes a tool
// execution error (isError true), which the model can read and correct.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Call        func(ctx context.Context, args json.RawMessage) (string, error)
}

// ServerInfo is reported to clients during initialize.
type ServerInfo struct {
	Name    string
	Version string
	// Instructions is optional guidance for the model, sent during initialize.
	Instructions string
}

// Server answers MCP requests from a stream of JSON-RPC messages.
type Server struct {
	info   ServerInfo
	tools  []Tool
	byName map[string]Tool
	logger *log.Logger
}

// NewServer builds a server. Tool names must be unique; logger may be nil. Logs never go to the protocol stream.
func NewServer(info ServerInfo, tools []Tool, logger *log.Logger) (*Server, error) {
	byName := make(map[string]Tool, len(tools))
	for _, t := range tools {
		if t.Name == "" || t.Call == nil {
			return nil, errors.New("mcp: every tool needs a name and a Call function")
		}
		if _, dup := byName[t.Name]; dup {
			return nil, fmt.Errorf("mcp: duplicate tool name %q", t.Name)
		}
		byName[t.Name] = t
	}
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}
	return &Server{info: info, tools: tools, byName: byName, logger: logger}, nil
}

// Serve reads messages from in, one per line, and writes each response as one line to out. It returns nil when in
// reaches EOF, and an error when reading or writing fails.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), MaxMessageBytes)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		reply := s.handle(ctx, line)
		if reply == nil {
			continue
		}
		reply = append(reply, '\n')
		if _, err := out.Write(reply); err != nil {
			return fmt.Errorf("write response: %w", err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read request: %w", err)
	}
	return nil
}

// rpcRequest is an incoming request or notification. ID is nil when the member is absent (a notification).
type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// handle returns the encoded reply for one line, or nil when nothing must be sent back.
func (s *Server) handle(ctx context.Context, line []byte) []byte {
	if line[0] != '[' {
		return s.handleOne(ctx, line)
	}
	var batch []json.RawMessage
	if err := json.Unmarshal(line, &batch); err != nil {
		return encodeResponse(rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"),
			Error: &rpcError{Code: CodeParseError, Message: "Parse error"}})
	}
	if len(batch) == 0 {
		return encodeResponse(rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"),
			Error: &rpcError{Code: CodeInvalidRequest, Message: "Invalid Request: empty batch"}})
	}
	var replies [][]byte
	for _, item := range batch {
		if reply := s.handleOne(ctx, item); reply != nil {
			replies = append(replies, reply)
		}
	}
	if len(replies) == 0 {
		return nil
	}
	return append(append([]byte{'['}, bytes.Join(replies, []byte{','})...), ']')
}

func (s *Server) handleOne(ctx context.Context, raw []byte) []byte {
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return encodeResponse(rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"),
			Error: &rpcError{Code: CodeParseError, Message: "Parse error"}})
	}
	isNotification := len(req.ID) == 0
	id := req.ID
	if isNotification {
		id = json.RawMessage("null")
	}
	if req.JSONRPC != "2.0" {
		return invalidRequest(id, isNotification, "jsonrpc must be \"2.0\"")
	}
	if req.Method == "" {
		// A response to a request this server never sends: nothing to do.
		if len(req.Result) > 0 || len(req.Error) > 0 {
			return nil
		}
		return invalidRequest(id, isNotification, "method is required")
	}
	if isNotification {
		// notifications/initialized and notifications/cancelled need no reply; requests run one at a time, so a
		// cancellation cannot interrupt a call in progress and is ignored.
		return nil
	}

	var result any
	var rpcErr *rpcError
	switch req.Method {
	case "initialize":
		result = s.initialize(req.Params)
	case "ping":
		result = struct{}{}
	case "tools/list":
		result = s.listTools()
	case "tools/call":
		result, rpcErr = s.callTool(ctx, req.Params)
	default:
		rpcErr = &rpcError{Code: CodeMethodNotFound, Message: "Method not found: " + req.Method}
	}
	if rpcErr != nil {
		return encodeResponse(rpcResponse{JSONRPC: "2.0", ID: id, Error: rpcErr})
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		s.logger.Printf("encode result for %s: %v", req.Method, err)
		return encodeResponse(rpcResponse{JSONRPC: "2.0", ID: id,
			Error: &rpcError{Code: -32603, Message: "Internal error"}})
	}
	return encodeResponse(rpcResponse{JSONRPC: "2.0", ID: id, Result: encoded})
}

func invalidRequest(id json.RawMessage, notification bool, why string) []byte {
	if notification {
		return nil
	}
	return encodeResponse(rpcResponse{JSONRPC: "2.0", ID: id,
		Error: &rpcError{Code: CodeInvalidRequest, Message: "Invalid Request: " + why}})
}

func (s *Server) initialize(params json.RawMessage) map[string]any {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &p) // a missing or odd value falls back to the latest revision
	version := LatestProtocolVersion
	if slices.Contains(supportedVersions, p.ProtocolVersion) {
		version = p.ProtocolVersion
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities": map[string]any{
			"tools": map[string]any{"listChanged": false},
		},
		"serverInfo": map[string]any{
			"name":    s.info.Name,
			"version": s.info.Version,
		},
		"instructions": s.info.Instructions,
	}
}

func (s *Server) listTools() map[string]any {
	out := make([]map[string]any, 0, len(s.tools))
	for _, t := range s.tools {
		out = append(out, map[string]any{
			"name":        t.Name,
			"description": t.Description,
			"inputSchema": t.InputSchema,
		})
	}
	return map[string]any{"tools": out}
}

func (s *Server) callTool(ctx context.Context, params json.RawMessage) (any, *rpcError) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Name == "" {
		return nil, &rpcError{Code: CodeInvalidParams, Message: "Invalid params: name is required"}
	}
	tool, ok := s.byName[p.Name]
	if !ok {
		return nil, &rpcError{Code: CodeInvalidParams, Message: "Unknown tool: " + p.Name}
	}
	text, err := s.run(ctx, tool, p.Arguments)
	if err != nil {
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": err.Error()}},
			"isError": true,
		}, nil
	}
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": false,
	}, nil
}

// run calls a tool and turns a panic into a tool error, so one bad call cannot stop the server.
func (s *Server) run(ctx context.Context, tool Tool, args json.RawMessage) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			s.logger.Printf("tool %s panicked: %v", tool.Name, r)
			text, err = "", errors.New("the tool failed unexpectedly")
		}
	}()
	return tool.Call(ctx, args)
}

func encodeResponse(r rpcResponse) []byte {
	if r.Result == nil && r.Error == nil {
		r.Result = json.RawMessage("{}")
	}
	out, err := json.Marshal(r)
	if err != nil {
		// Unreachable for the types above; keep the protocol alive with a fixed error.
		return []byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":"Internal error"}}`)
	}
	return out
}
