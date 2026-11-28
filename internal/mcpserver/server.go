// Package mcpserver exposes NFCX to an MCP client (Claude Desktop, Cursor, an
// agent, ...) over stdio. It drives exactly the same app.Service the GUI uses,
// so every operation the window offers is available headless, and every event
// the service emits is captured and can be read back - that is how an AI gets to
// see "all output", including raw engine stdout/stderr.
package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BennyThink/NFCX/app"
)

// Version is reported to the client in initialize.
const Version = "0.1.0"

// protocolVersion is the MCP revision this server implements.
const protocolVersion = "2024-11-05"

// Event is one captured service event.
type Event struct {
	Seq     uint64          `json:"seq"`
	Name    string          `json:"name"`
	Payload json.RawMessage `json:"payload"`
	Time    string          `json:"time"`
}

// Collector implements app.EventEmitter and keeps a bounded history so tools can
// return everything that happened during an operation.
type Collector struct {
	mu     sync.Mutex
	events []Event
	seq    uint64
	limit  int
}

// NewCollector keeps up to limit events (0 means 20000).
func NewCollector(limit int) *Collector {
	if limit <= 0 {
		limit = 20000
	}
	return &Collector{limit: limit}
}

// Emit records one event.
func (c *Collector) Emit(name string, payload any) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		encoded = []byte(fmt.Sprintf("%q", fmt.Sprint(payload)))
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	event := Event{Seq: c.seq, Name: name, Payload: encoded, Time: time.Now().UTC().Format(time.RFC3339Nano)}
	c.events = append(c.events, event)
	if len(c.events) > c.limit {
		c.events = c.events[len(c.events)-c.limit:]
	}
}

// Since returns every event with Seq > seq.
func (c *Collector) Since(seq uint64) []Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.events) == 0 {
		return nil
	}
	start := 0
	if seq > 0 {
		for index, event := range c.events {
			if event.Seq > seq {
				start = index
				break
			}
			start = index + 1
		}
	}
	out := make([]Event, len(c.events)-start)
	copy(out, c.events[start:])
	return out
}

// Seq reports the newest sequence number.
func (c *Collector) Seq() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.seq
}

// Server speaks newline-delimited JSON-RPC 2.0 on stdin/stdout.
type Server struct {
	service *app.Service
	events  *Collector
	out     *bufio.Writer
	writeMu sync.Mutex
}

// Run starts a standalone headless server on stdio and blocks until stdin closes.
// It owns its own app.Service, so it opens the reader itself.
func Run(stdin io.Reader, stdout io.Writer) error {
	collector := NewCollector(0)
	return Serve(app.NewService(collector), collector, stdin, stdout)
}

// Serve speaks MCP over an existing read/write pair, driving the supplied
// service. The GUI uses this to expose itself: the window keeps the reader and
// the agent talks to the same app.Service instance through a socket.
func Serve(service *app.Service, collector *Collector, r io.Reader, w io.Writer) error {
	if service == nil {
		return fmt.Errorf("mcpserver: service is required")
	}
	if collector == nil {
		collector = NewCollector(0)
	}
	server := &Server{service: service, events: collector, out: bufio.NewWriter(w)}
	reader := bufio.NewScanner(r)
	reader.Buffer(make([]byte, 0, 1<<20), 8<<20)
	for reader.Scan() {
		line := strings.TrimSpace(reader.Text())
		if line == "" {
			continue
		}
		server.handle([]byte(line))
	}
	return reader.Err()
}

func (s *Server) handle(line []byte) {
	var request struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id"`
		Method  string          `json:"method"`
		Params  json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(line, &request); err != nil {
		s.write(map[string]any{"jsonrpc": "2.0", "id": nil,
			"error": map[string]any{"code": -32700, "message": "parse error: " + err.Error()}})
		return
	}
	// Notifications carry no id and must not be answered.
	isNotification := len(request.ID) == 0 || string(request.ID) == "null"

	switch request.Method {
	case "initialize":
		s.write(map[string]any{
			"jsonrpc": "2.0", "id": request.ID,
			"result": map[string]any{
				"protocolVersion": protocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
				"serverInfo":      map[string]any{"name": "nfcx", "version": Version},
				"instructions":    "NFCX 读卡器控制台。先用 nfcx_status 看设备/卡片/引擎，再扫描或恢复密钥；nfcx_log 可取回全部原始输出。",
			},
		})
	case "notifications/initialized", "initialized":
		return
	case "ping":
		if !isNotification {
			s.write(map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": map[string]any{}})
		}
	case "tools/list":
		s.write(map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": map[string]any{"tools": toolDefinitions()}})
	case "tools/call":
		s.handleToolCall(request.ID, request.Params)
	default:
		if isNotification {
			return
		}
		s.write(map[string]any{"jsonrpc": "2.0", "id": request.ID,
			"error": map[string]any{"code": -32601, "message": "unknown method: " + request.Method}})
	}
}

func (s *Server) write(payload map[string]any) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	s.out.Write(encoded)
	s.out.WriteByte('\n')
	s.out.Flush()
}

type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func (s *Server) handleToolCall(id json.RawMessage, raw json.RawMessage) {
	var params toolCallParams
	if err := json.Unmarshal(raw, &params); err != nil {
		s.writeToolError(id, "bad params: "+err.Error())
		return
	}
	result, err := s.dispatch(params.Name, params.Arguments)
	if err != nil {
		s.writeToolError(id, err.Error())
		return
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		s.writeToolError(id, "encode result: "+err.Error())
		return
	}
	s.write(map[string]any{
		"jsonrpc": "2.0", "id": id,
		"result": map[string]any{
			"content": []any{map[string]any{"type": "text", "text": string(encoded)}},
			"isError": false,
		},
	})
}

func (s *Server) writeToolError(id json.RawMessage, message string) {
	s.write(map[string]any{
		"jsonrpc": "2.0", "id": id,
		"result": map[string]any{
			"content": []any{map[string]any{"type": "text", "text": "错误：" + message}},
			"isError": true,
		},
	})
}

func (s *Server) dispatch(name string, raw json.RawMessage) (any, error) {
	switch name {
	case "nfcx_status":
		return s.status(), nil
	case "nfcx_devices":
		return s.devices()
	case "nfcx_connect":
		var args struct {
			ConnString string `json:"connString"`
		}
		if err := decodeArgs(raw, &args); err != nil {
			return nil, err
		}
		if strings.TrimSpace(args.ConnString) == "" {
			return nil, fmt.Errorf("connString 必填，例如 pn532_uart:/dev/ttyUSB0")
		}
		if err := s.service.ConnectDevice(args.ConnString); err != nil {
			return nil, err
		}
		return s.status(), nil
	case "nfcx_scan_keys":
		return s.scanKeys(raw)
	case "nfcx_recover_keys":
		return s.recoverKeys(raw)
	case "nfcx_read_card":
		return s.readCard()
	case "nfcx_keys_list":
		return map[string]any{"keys": s.service.KeyCatalog()}, nil
	case "nfcx_keys_add":
		var args struct {
			Value string `json:"value"`
		}
		if err := decodeArgs(raw, &args); err != nil {
			return nil, err
		}
		keys, err := s.service.AddKey(args.Value)
		if err != nil {
			return nil, err
		}
		return map[string]any{"keys": keys}, nil
	case "nfcx_cloud_dictionary":
		return s.cloudDictionary(raw)
	case "nfcx_mfkey32":
		var args app.Mfkey32RecoverRequestDTO
		if err := decodeArgs(raw, &args); err != nil {
			return nil, err
		}
		return s.service.RecoverMfkey32(args)
	case "nfcx_static_nested":
		var args app.StaticNestedRecoverRequestDTO
		if err := decodeArgs(raw, &args); err != nil {
			return nil, err
		}
		return s.service.RecoverStaticNested(args)
	case "nfcx_diagnostics":
		return map[string]any{
			"report":       s.service.Diagnostics(),
			"mfoc":         s.service.MFoCStatus(),
			"mfcuk":        s.service.MFCUKStatus(),
			"mfkey32":      s.service.Mfkey32Status(),
			"staticNested": s.service.StaticNestedStatus(),
		}, nil
	case "nfcx_log":
		var args struct {
			Since uint64 `json:"since"`
			Limit int    `json:"limit"`
		}
		if err := decodeArgs(raw, &args); err != nil {
			return nil, err
		}
		events := s.events.Since(args.Since)
		if args.Limit > 0 && len(events) > args.Limit {
			events = events[len(events)-args.Limit:]
		}
		return map[string]any{"events": events, "nextSeq": s.events.Seq(), "count": len(events)}, nil
	case "nfcx_cancel":
		var args struct {
			TaskID string `json:"taskId"`
		}
		if err := decodeArgs(raw, &args); err != nil {
			return nil, err
		}
		if err := s.service.CancelTask(args.TaskID); err != nil {
			return nil, err
		}
		return map[string]any{"cancelled": args.TaskID}, nil
	default:
		return nil, fmt.Errorf("未知工具：%s", name)
	}
}

func decodeArgs(raw json.RawMessage, target any) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	return json.Unmarshal(raw, target)
}

// status renders everything an operator (or an agent) needs before acting.
func (s *Server) status() map[string]any {
	dashboard := s.service.Dashboard()
	return map[string]any{
		"dashboard":       dashboard,
		"cloudDictionary": s.service.CloudDictionaryStatus(),
		"engines": map[string]any{
			"mfoc":    s.service.MFoCStatus(),
			"mfcuk":   s.service.MFCUKStatus(),
			"mfkey32": s.service.Mfkey32Status(),
		},
		"keys":    s.service.KeyCatalog(),
		"lastSeq": s.events.Seq(),
	}
}

func (s *Server) devices() (any, error) {
	devices, err := s.service.RefreshDevices()
	if err != nil {
		return map[string]any{"devices": devices, "error": err.Error()}, nil
	}
	return map[string]any{"devices": devices}, nil
}

func (s *Server) scanKeys(raw json.RawMessage) (any, error) {
	var args struct {
		CloudTop      int  `json:"cloudTop"`
		CloudSlots    int  `json:"cloudSlots"`
		BudgetSeconds int  `json:"budgetSeconds"`
		SkipExtended  bool `json:"skipExtended"`
		DiscardDirty  bool `json:"discardDirty"`
	}
	if err := decodeArgs(raw, &args); err != nil {
		return nil, err
	}
	if args.CloudTop > 0 {
		if _, err := s.service.SetCloudKeyLimit(args.CloudTop); err != nil {
			return nil, err
		}
	}
	if args.CloudSlots > 0 {
		s.service.SetCloudScanSlots(args.CloudSlots)
	}
	if args.BudgetSeconds > 0 {
		s.service.SetCloudScanBudget(args.BudgetSeconds)
	}
	mark := s.events.Seq()
	task, err := s.service.StartKeyScan(args.DiscardDirty)
	if err != nil {
		return nil, err
	}
	events, finished := s.waitTask(task.ID, 30*time.Minute)
	return map[string]any{
		"task":     task,
		"finished": finished,
		"keys":     s.service.KeyCatalog(),
		"events":   events,
		"sinceSeq": mark,
		"nextSeq":  s.events.Seq(),
	}, nil
}

func (s *Server) recoverKeys(raw json.RawMessage) (any, error) {
	var args struct {
		DarksideSeconds   int  `json:"darksideSeconds"`
		NestedSeconds     int  `json:"nestedSeconds"`
		HardnestedSeconds int  `json:"hardnestedSeconds"`
		SkipExtended      bool `json:"skipExtended"`
		DiscardDirty      bool `json:"discardDirty"`
	}
	if err := decodeArgs(raw, &args); err != nil {
		return nil, err
	}
	// Timeouts are not part of the start request; the service uses its defaults.
	_ = args.DarksideSeconds
	_ = args.NestedSeconds
	_ = args.HardnestedSeconds
	request := app.KeyRecoveryStartRequestDTO{DiscardDirty: args.DiscardDirty, Authorized: true}
	mark := s.events.Seq()
	task, err := s.service.StartKeyRecovery(request)
	if err != nil {
		return nil, err
	}
	events, finished := s.waitTask(task.ID, 8*time.Hour)
	return map[string]any{
		"task":     task,
		"finished": finished,
		"keys":     s.service.KeyCatalog(),
		"events":   events,
		"sinceSeq": mark,
		"nextSeq":  s.events.Seq(),
	}, nil
}

func (s *Server) readCard() (any, error) {
	mark := s.events.Seq()
	task, err := s.service.StartReadCard(false)
	if err != nil {
		return nil, err
	}
	events, finished := s.waitTask(task.ID, 30*time.Minute)
	return map[string]any{
		"task":      task,
		"finished":  finished,
		"workbench": s.service.Workbench(),
		"events":    events,
		"sinceSeq":  mark,
	}, nil
}

func (s *Server) cloudDictionary(raw json.RawMessage) (any, error) {
	var args struct {
		Path   *string `json:"path"`
		Limit  *int    `json:"limit"`
		Slots  *int    `json:"slots"`
		Budget *int    `json:"budgetSeconds"`
	}
	if err := decodeArgs(raw, &args); err != nil {
		return nil, err
	}
	if args.Path != nil {
		if _, err := s.service.SetCloudDictionaryPath(*args.Path); err != nil {
			return nil, err
		}
	}
	if args.Limit != nil {
		if _, err := s.service.SetCloudKeyLimit(*args.Limit); err != nil {
			return nil, err
		}
	}
	if args.Slots != nil {
		s.service.SetCloudScanSlots(*args.Slots)
	}
	if args.Budget != nil {
		s.service.SetCloudScanBudget(*args.Budget)
	}
	return s.service.CloudDictionaryStatus(), nil
}

// waitTask polls the captured events until the task reports a terminal state.
func (s *Server) waitTask(taskID string, timeout time.Duration) ([]Event, bool) {
	deadline := time.Now().Add(timeout)
	cursor := uint64(0)
	collected := make([]Event, 0, 256)
	for {
		for _, event := range s.events.Since(cursor) {
			cursor = event.Seq
			collected = append(collected, event)
			if isTerminalTaskEvent(event, taskID) {
				return collected, true
			}
		}
		if time.Now().After(deadline) {
			return collected, false
		}
		time.Sleep(120 * time.Millisecond)
	}
}

func isTerminalTaskEvent(event Event, taskID string) bool {
	if event.Name != app.TaskEventName {
		return false
	}
	var payload struct {
		TaskID string `json:"taskId"`
		Type   string `json:"type"`
	}
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return false
	}
	if payload.TaskID != taskID {
		return false
	}
	return payload.Type == app.TaskEventCompleted || payload.Type == app.TaskEventCancelled || payload.Type == "failed"
}

var _ = strconv.Itoa
var _ = context.Background
