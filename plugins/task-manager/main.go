package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	pluginID          = "heqyu.task-manager"
	pageID            = "tasks"
	doubleClickWindow = 600 * time.Millisecond
)

type Task struct {
	Name         string            `json:"name"`
	Command      string            `json:"command"`
	Args         []string          `json:"args"`
	Cwd          string            `json:"cwd"`
	Env          map[string]string `json:"env"`
	DependsOn    []string          `json:"depends_on"`
	DependsOrder string            `json:"depends_order"`
	Line         int               `json:"line"`
}

type State struct {
	Locale         string
	Workspace      string
	Open           map[string]bool
	Tasks          []Task
	Favorites      []string
	Selected       string
	Expanded       map[string]bool
	Filter         string
	Running        map[string]int64
	TerminalTasks  map[int64]string
	RunQueue       [][]Task
	RunIndex       int
	StageRemaining int
	LastClickItem  string
	LastClickAt    time.Time
	NextID         int64
	Pending        map[int64]func(result map[string]any, failure any)
}

var state = State{
	Locale:        "zh-CN",
	Open:          map[string]bool{},
	Favorites:     []string{},
	Expanded:      map[string]bool{"favorites": true, "workspace": true},
	Running:       map[string]int64{},
	TerminalTasks: map[int64]string{},
	Pending:       map[int64]func(result map[string]any, failure any){},
}

var stdout = bufio.NewWriter(os.Stdout)

func sendRaw(payload map[string]any) {
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(stdout, "Content-Length: %d\r\n\r\n", len(body))
	stdout.Write(body)
	stdout.Flush()
}

func notify(method string, params map[string]any) {
	sendRaw(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

func request(method string, params map[string]any, then func(result map[string]any, failure any)) int64 {
	state.NextID++
	id := state.NextID
	if then != nil {
		state.Pending[id] = then
	}
	sendRaw(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	return id
}

func reply(id any, result map[string]any) {
	sendRaw(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func report(message, level string) {
	notify("winc/notify", map[string]any{"message": message, "level": level})
}

func readMessage(reader *bufio.Reader) (map[string]any, error) {
	length := -1
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		name, value, _ := strings.Cut(line, ":")
		if strings.EqualFold(strings.TrimSpace(name), "Content-Length") {
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				return nil, err
			}
			length = n
		}
	}
	if length < 0 {
		return nil, io.ErrUnexpectedEOF
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	var msg map[string]any
	if err := json.Unmarshal(body, &msg); err != nil {
		return msg, nil
	}
	return msg, nil
}

func textOf(value any) string {
	s, _ := value.(string)
	return s
}

func mapOf(value any) map[string]any {
	m, _ := value.(map[string]any)
	return m
}

func boolOf(value any) bool {
	b, _ := value.(bool)
	return b
}

func intOf(value any) int64 {
	switch n := value.(type) {
	case float64:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	case int64:
		return n
	}
	return 0
}

func handleMessage(msg map[string]any) bool {
	method := textOf(msg["method"])
	params := mapOf(msg["params"])
	if params == nil {
		params = map[string]any{}
	}
	if _, hasMethod := msg["method"]; !hasMethod {
		if id, ok := msg["id"]; ok {
			if then := state.Pending[intOf(id)]; then != nil {
				delete(state.Pending, intOf(id))
				then(mapOf(msg["result"]), msg["error"])
			}
		}
		return false
	}
	switch method {
	case "winc/initialize":
		state.Locale = textOf(params["locale"])
		if state.Locale == "" {
			state.Locale = "zh-CN"
		}
		state.Workspace = textOf(mapOf(params["workspace"])["path"])
		loadPersisted()
		refresh()
		declareCommands()
		notify("winc/watchFiles", map[string]any{"patterns": []string{".winc/run.json"}})
	case "winc/settingsChanged", "winc/workspaceChanged", "winc/foldersChanged", "winc/filesChanged":
		if method == "winc/workspaceChanged" {
			state.Workspace = textOf(mapOf(params["workspace"])["path"])
		}
		refresh()
	case "winc/pageOpened":
		if page := textOf(params["page"]); page != "" {
			state.Open[page] = true
			renderAll()
		}
	case "winc/pageClosed":
		delete(state.Open, textOf(params["page"]))
	case "winc/click":
		handleClick(params)
	case "winc/change":
		handleChange(params)
	case "winc/input", "winc/submit":
		if textOf(params["id"]) == "filter" {
			if v, ok := params["value"].(string); ok {
				state.Filter = v
				renderTree()
			}
		}
	case "winc/command":
		switch textOf(params["id"]) {
		case "run-task":
			pickTask()
		case "refresh-tasks":
			refresh()
		}
	case "winc/terminalExited":
		if id := intOf(params["id"]); id > 0 {
			if _, ok := state.TerminalTasks[id]; ok {
				onWait(id)
			}
		}
	case "winc/exit":
		return true
	}
	return false
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		msg, err := readMessage(reader)
		if err != nil || msg == nil || handleMessage(msg) {
			return
		}
	}
}
