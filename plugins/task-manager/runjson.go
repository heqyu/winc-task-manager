package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var texts = map[string]map[string]string{
	"zh-CN": {
		"favorites":      "收藏夹",
		"workspace":      "工作区",
		"run":            "运行",
		"terminal":       "查看终端",
		"favorite":       "收藏",
		"unfavorite":     "取消收藏",
		"goto":           "转到文件",
		"refresh":        "刷新",
		"cancel":         "取消",
		"filter":         "筛选任务...",
		"empty":          "在 .winc/run.json 的 configurations 中添加任务",
		"no_workspace":   "请先打开一个工作区",
		"no_config":      "找不到 .winc/run.json",
		"pick":           "选择要运行的任务",
		"confirm_title":  "确认运行任务",
		"confirm_run":    "运行「{name}」",
		"dep_failed":     "任务「{name}」失败，已停止后续任务",
		"tip":            "命令行：{line}\n工作目录：{cwd}{env}{deps}\n单击选中，双击运行",
		"run_tip":        "运行「{name}」",
		"terminal_tip":   "查看「{name}」的终端",
		"favorite_tip":   "收藏「{name}」",
		"unfavorite_tip": "取消收藏「{name}」",
		"goto_tip":       "在 .winc/run.json 中定位「{name}」",
		"refresh_tip":    "重新读取 .winc/run.json",
	},
	"en-US": {
		"favorites":      "Favorites",
		"workspace":      "Workspace",
		"run":            "Run",
		"terminal":       "Show Terminal",
		"favorite":       "Favorite",
		"unfavorite":     "Unfavorite",
		"goto":           "Go to File",
		"refresh":        "Refresh",
		"cancel":         "Cancel",
		"filter":         "Filter tasks...",
		"empty":          "Add tasks under configurations in .winc/run.json",
		"no_workspace":   "Open a workspace first",
		"no_config":      ".winc/run.json not found",
		"pick":           "Select a task to run",
		"confirm_title":  "Confirm running task",
		"confirm_run":    "Run \"{name}\"",
		"dep_failed":     "Task \"{name}\" failed; remaining tasks stopped",
		"tip":            "Command: {line}\nCwd: {cwd}{env}{deps}\nClick to select, double-click to run",
		"run_tip":        "Run \"{name}\"",
		"terminal_tip":   "Show terminal of \"{name}\"",
		"favorite_tip":   "Favorite \"{name}\"",
		"unfavorite_tip": "Unfavorite \"{name}\"",
		"goto_tip":       "Reveal \"{name}\" in .winc/run.json",
		"refresh_tip":    "Reload .winc/run.json",
	},
}

func tr(key string, pairs ...string) string {
	table := texts[state.Locale]
	if table == nil {
		table = texts["zh-CN"]
	}
	out := table[key]
	if out == "" {
		out = key
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		out = strings.ReplaceAll(out, "{"+pairs[i]+"}", pairs[i+1])
	}
	return out
}

func stripJSONC(text string) string {
	var out strings.Builder
	runes := []rune(text)
	quote := rune(0)
	for i := 0; i < len(runes); {
		c := runes[i]
		if quote != 0 {
			out.WriteRune(c)
			if c == '\\' && i+1 < len(runes) {
				out.WriteRune(runes[i+1])
				i += 2
				continue
			}
			if c == quote {
				quote = 0
			}
			i++
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			out.WriteRune(c)
			i++
			continue
		}
		if c == '/' && i+1 < len(runes) && runes[i+1] == '/' {
			for i < len(runes) && runes[i] != '\n' {
				out.WriteRune(' ')
				i++
			}
			continue
		}
		if c == '/' && i+1 < len(runes) && runes[i+1] == '*' {
			out.WriteString("  ")
			i += 2
			for i < len(runes) && !(runes[i] == '*' && i+1 < len(runes) && runes[i+1] == '/') {
				if runes[i] == '\n' {
					out.WriteRune('\n')
				} else {
					out.WriteRune(' ')
				}
				i++
			}
			if i < len(runes) {
				out.WriteString("  ")
				i += 2
			}
			continue
		}
		out.WriteRune(c)
		i++
	}
	return out.String()
}

func stripTrailingCommas(text string) string {
	var out strings.Builder
	runes := []rune(text)
	quote := rune(0)
	for i := 0; i < len(runes); {
		c := runes[i]
		if quote != 0 {
			out.WriteRune(c)
			if c == '\\' && i+1 < len(runes) {
				out.WriteRune(runes[i+1])
				i += 2
				continue
			}
			if c == quote {
				quote = 0
			}
			i++
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			out.WriteRune(c)
			i++
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(runes) && strings.ContainsRune(" \t\r\n", runes[j]) {
				j++
			}
			if j < len(runes) && (runes[j] == ']' || runes[j] == '}') {
				i++
				continue
			}
		}
		out.WriteRune(c)
		i++
	}
	return out.String()
}

func parseJSONC(text string) (map[string]any, error) {
	clean := stripTrailingCommas(stripJSONC(text))
	var data map[string]any
	err := json.Unmarshal([]byte(clean), &data)
	return data, err
}

func findNameLine(lines []string, name string) int {
	pattern, err := regexp.Compile(`"name"\s*:\s*"` + regexp.QuoteMeta(name) + `"`)
	if err != nil {
		return 1
	}
	for i, line := range lines {
		if pattern.MatchString(line) {
			return i + 1
		}
	}
	return 1
}

func runConfigPath(root string) string {
	return filepath.Join(root, ".winc", "run.json")
}

func loadTasks(root string) []Task {
	if root == "" {
		return nil
	}
	raw, err := os.ReadFile(runConfigPath(root))
	if err != nil {
		return nil
	}
	text := string(raw)
	data, err := parseJSONC(text)
	if err != nil {
		return nil
	}
	list, ok := data["configurations"].([]any)
	if !ok {
		return nil
	}
	lines := strings.Split(text, "\n")
	tasks := make([]Task, 0, len(list))
	for _, item := range list {
		obj, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name := strings.TrimSpace(textOf(obj["name"]))
		command := strings.TrimSpace(textOf(obj["command"]))
		if name == "" || command == "" {
			continue
		}
		task := Task{
			Name:         name,
			Command:      command,
			Args:         []string{},
			Env:          map[string]string{},
			DependsOn:    []string{},
			DependsOrder: "parallel",
			Line:         findNameLine(lines, name),
		}
		if args, ok := obj["args"].([]any); ok {
			for _, arg := range args {
				task.Args = append(task.Args, fmt.Sprint(arg))
			}
		}
		if cwd := textOf(obj["cwd"]); strings.TrimSpace(cwd) != "" {
			task.Cwd = cwd
		}
		if env, ok := obj["env"].(map[string]any); ok {
			for k, v := range env {
				task.Env[k] = fmt.Sprint(v)
			}
		}
		if deps, ok := obj["dependsOn"].([]any); ok {
			for _, dep := range deps {
				if s, ok := dep.(string); ok {
					task.DependsOn = append(task.DependsOn, s)
				}
			}
		}
		if textOf(obj["dependsOrder"]) == "sequence" {
			task.DependsOrder = "sequence"
		}
		tasks = append(tasks, task)
	}
	return tasks
}

func stateFilePath() string {
	var base string
	if os.PathSeparator == '\\' {
		base = os.Getenv("APPDATA")
		if base == "" {
			home, _ := os.UserHomeDir()
			base = home
		}
	} else {
		base = os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, _ := os.UserHomeDir()
			base = filepath.Join(home, ".config")
		}
	}
	return filepath.Join(base, "winc", "task-manager", "favorites.json")
}

func loadPersisted() {
	favorites := []string{}
	expanded := map[string]bool{"favorites": true, "workspace": true}
	raw, err := os.ReadFile(stateFilePath())
	if err == nil {
		var data map[string]any
		if json.Unmarshal(raw, &data) == nil && data != nil {
			if list, ok := data["favorites"].([]any); ok {
				for _, item := range list {
					if s, ok := item.(string); ok && !contains(favorites, s) {
						favorites = append(favorites, s)
					}
				}
			} else {
				for _, value := range data {
					if list, ok := value.([]any); ok {
						for _, item := range list {
							if s, ok := item.(string); ok && !contains(favorites, s) {
								favorites = append(favorites, s)
							}
						}
					}
				}
			}
			if saved, ok := data["expanded"].(map[string]any); ok {
				for _, group := range []string{"favorites", "workspace"} {
					if v, ok := saved[group].(bool); ok {
						expanded[group] = v
					}
				}
			}
		}
	}
	state.Favorites = favorites
	state.Expanded = expanded
}

func savePersisted() {
	path := stateFilePath()
	data := map[string]any{"favorites": state.Favorites, "expanded": state.Expanded}
	body, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	temp := path + ".tmp"
	if err := os.WriteFile(temp, body, 0o644); err == nil {
		os.Rename(temp, path)
	}
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func taskFromItem(item any) string {
	s, ok := item.(string)
	if !ok {
		return ""
	}
	for _, prefix := range []string{"fav:", "ws:"} {
		if strings.HasPrefix(s, prefix) {
			return strings.TrimPrefix(s, prefix)
		}
	}
	return ""
}

func selectedName() string {
	return taskFromItem(state.Selected)
}

func taskByName(name string) (Task, bool) {
	for _, task := range state.Tasks {
		if task.Name == name {
			return task, true
		}
	}
	return Task{}, false
}
