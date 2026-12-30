package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func splitWords(line string, windows bool) []string {
	words := []string{}
	var current strings.Builder
	quote := rune(0)
	has := false
	runes := []rune(line)
	for i := 0; i < len(runes); {
		c := runes[i]
		if quote != 0 {
			if !windows && c == '\\' && i+1 < len(runes) && (runes[i+1] == quote || runes[i+1] == '\\') {
				current.WriteRune(runes[i+1])
				i += 2
				continue
			}
			if c == quote {
				quote = 0
				i++
				continue
			}
			current.WriteRune(c)
			i++
			continue
		}
		if c == '"' || (!windows && c == '\'') {
			quote = c
			has = true
			i++
			continue
		}
		if !windows && c == '\\' && i+1 < len(runes) {
			current.WriteRune(runes[i+1])
			has = true
			i += 2
			continue
		}
		if c == ' ' || c == '\t' {
			if has {
				words = append(words, current.String())
				current.Reset()
				has = false
			}
			i++
			continue
		}
		current.WriteRune(c)
		has = true
		i++
	}
	if has {
		words = append(words, current.String())
	}
	return words
}

func shellWords() []string {
	shell := ""
	if path := configPath(); path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			if cfg, err := parseJSONC(string(raw)); err == nil {
				terminal := mapOf(cfg["terminal"])
				switch value := terminal["shell"].(type) {
				case string:
					shell = value
				case map[string]any:
					if isWindows() {
						shell = textOf(value["windows"])
					} else {
						shell = textOf(value["default"])
					}
				}
			}
		}
	}
	if strings.TrimSpace(shell) != "" {
		if words := splitWords(shell, isWindows()); len(words) > 0 {
			return words
		}
	}
	if isWindows() {
		return []string{"powershell.exe"}
	}
	return []string{"/bin/sh"}
}

func isWindows() bool {
	return os.PathSeparator == '\\'
}

func quoteArg(arg string) string {
	if isWindows() {
		if strings.ContainsAny(arg, " \t\"&|<>^") {
			return `"` + strings.ReplaceAll(arg, `"`, `\"`) + `"`
		}
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

func commandLine(task Task) string {
	line := task.Command
	if len(task.Args) > 0 {
		parts := make([]string, 0, len(task.Args)+1)
		parts = append(parts, line)
		for _, arg := range task.Args {
			parts = append(parts, quoteArg(arg))
		}
		line = strings.Join(parts, " ")
	}
	return line
}

func splitEnv(env map[string]string) (map[string]string, map[string]string) {
	clean := map[string]string{}
	inline := map[string]string{}
	for k, v := range env {
		if k == "" || strings.ContainsAny(k, "=\x00") || strings.ContainsRune(v, '\x00') || len(v) > 32768 {
			continue
		}
		upper := strings.ToUpper(k)
		if upper == "PATH" || upper == "HOME" || upper == "USERPROFILE" {
			inline[k] = v
		} else {
			clean[k] = v
		}
	}
	return clean, inline
}

func terminalParams(task Task) map[string]any {
	words := shellWords()
	program := strings.ToLower(filepath.Base(words[0]))
	line := commandLine(task)
	clean, inline := splitEnv(task.Env)
	if len(inline) > 0 {
		keys := make([]string, 0, len(inline))
		for k := range inline {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(inline))
		if isWindows() && strings.Contains(program, "cmd") {
			for _, k := range keys {
				parts = append(parts, `set "`+k+"="+inline[k]+`"`)
			}
			line = strings.Join(parts, " && ") + " && " + line
		} else if isWindows() && (strings.Contains(program, "powershell") || strings.Contains(program, "pwsh")) {
			for _, k := range keys {
				parts = append(parts, "$env:"+k+"='"+strings.ReplaceAll(inline[k], "'", "''")+"'")
			}
			line = strings.Join(parts, "; ") + "; " + line
		} else {
			for _, k := range keys {
				parts = append(parts, k+"="+quoteArg(inline[k]))
			}
			line = strings.Join(parts, " ") + " " + line
		}
	}
	var argv []string
	if isWindows() {
		switch {
		case strings.Contains(program, "cmd"):
			argv = append(append([]string{}, words...), "/d", "/s", "/c", `"`+line+`"`)
		case strings.Contains(program, "powershell"), strings.Contains(program, "pwsh"):
			argv = append(append([]string{}, words...), "-NoLogo", "-Command", line)
		default:
			argv = append(append([]string{}, words...), "-c", line)
		}
	} else {
		argv = append(append([]string{}, words...), "-c", line)
	}
	cwd := state.Workspace
	if task.Cwd != "" {
		if filepath.IsAbs(task.Cwd) {
			cwd = task.Cwd
		} else {
			cwd = filepath.Join(state.Workspace, task.Cwd)
		}
	}
	params := map[string]any{
		"argv":  argv,
		"cwd":   map[string]any{"path": cwd},
		"title": "Task: " + task.Name,
		"show":  true,
	}
	if len(clean) > 0 {
		params["env"] = clean
	}
	return params
}

func resolvePlan(configs []Task, target string) ([][]Task, error) {
	byName := map[string]Task{}
	for _, t := range configs {
		byName[t.Name] = t
	}
	visiting := []string{}
	done := map[string]int{}
	stages := [][]Task{}
	var visit func(name string, minStage int) (int, error)
	visit = func(name string, minStage int) (int, error) {
		for _, v := range visiting {
			if v == name {
				return -1, os.ErrInvalid
			}
		}
		if finished, ok := done[name]; ok {
			return finished, nil
		}
		cfg, ok := byName[name]
		if !ok {
			return -1, os.ErrNotExist
		}
		visiting = append(visiting, name)
		depsEnd := -1
		cursor := minStage
		sequence := cfg.DependsOrder == "sequence"
		for _, dep := range cfg.DependsOn {
			start := minStage
			if sequence {
				start = cursor
			}
			end, err := visit(dep, start)
			if err != nil {
				return -1, err
			}
			if end >= 0 {
				if depsEnd < end {
					depsEnd = end
				}
				if sequence {
					cursor = end + 1
				}
			}
		}
		visiting = visiting[:len(visiting)-1]
		finished := -1
		if cfg.Command != "" {
			stage := minStage
			if depsEnd >= 0 && depsEnd+1 > stage {
				stage = depsEnd + 1
			}
			for len(stages) <= stage {
				stages = append(stages, []Task{})
			}
			stages[stage] = append(stages[stage], cfg)
			finished = stage
		}
		done[name] = finished
		return finished, nil
	}
	if _, err := visit(target, 0); err != nil {
		return nil, err
	}
	result := [][]Task{}
	for _, stage := range stages {
		if len(stage) > 0 {
			result = append(result, stage)
		}
	}
	return result, nil
}

func exitFailed(result map[string]any, failure any) bool {
	if failure != nil {
		return true
	}
	if result == nil {
		return false
	}
	if code, ok := result["code"]; ok && code != nil && intOf(code) != 0 {
		return true
	}
	if signal, ok := result["signal"]; ok && signal != nil {
		return true
	}
	return false
}

func onWait(tid int64, result map[string]any, failure any) {
	name, ok := state.TerminalTasks[tid]
	if !ok {
		return
	}
	delete(state.TerminalTasks, tid)
	for taskName, active := range state.Running {
		if active == tid {
			delete(state.Running, taskName)
		}
	}
	if exitFailed(result, failure) {
		state.RunFailed = true
		report(tr("dep_failed", "name", name), "error")
	}
	stageDone()
	renderToolbar()
}

func onOpen(task Task, result map[string]any, failure any) {
	if failure != nil || result == nil || result["id"] == nil {
		reason := "openTerminal failed"
		if failure != nil {
			reason = fmtFailure(failure)
		}
		state.RunFailed = true
		report(task.Name+": "+reason, "error")
		stageDone()
		renderTree()
		return
	}
	tid := intOf(result["id"])
	state.Running[task.Name] = tid
	state.TerminalTasks[tid] = task.Name
	request("winc/waitTerminal", map[string]any{"id": tid}, func(res map[string]any, err any) {
		onWait(tid, res, err)
	})
	renderToolbar()
	renderTree()
}

func fmtFailure(value any) string {
	if s, ok := value.(string); ok {
		return s
	}
	if m, ok := value.(map[string]any); ok {
		if s, ok := m["message"].(string); ok {
			return s
		}
	}
	return "unknown error"
}

func stageDone() {
	if state.RunFailed {
		state.RunQueue = nil
		state.RunFailed = false
		renderTree()
		return
	}
	if state.StageRemaining <= 0 {
		return
	}
	state.StageRemaining--
	if state.StageRemaining > 0 {
		return
	}
	state.RunIndex++
	if state.RunIndex < len(state.RunQueue) {
		runNextStage()
	} else {
		state.RunQueue = nil
		renderTree()
	}
}

func runNextStage() {
	stage := state.RunQueue[state.RunIndex]
	runnable := make([]Task, 0, len(stage))
	for _, t := range stage {
		if t.Command != "" {
			runnable = append(runnable, t)
		}
	}
	if len(runnable) == 0 {
		state.StageRemaining = 1
		stageDone()
		return
	}
	state.StageRemaining = len(runnable)
	for _, task := range runnable {
		t := task
		request("winc/openTerminal", terminalParams(t), func(res map[string]any, err any) {
			onOpen(t, res, err)
		})
	}
}

func runTask(name string) {
	task, ok := taskByName(name)
	if !ok {
		return
	}
	if state.Workspace == "" {
		report(tr("no_workspace"), "warning")
		return
	}
	stages, err := resolvePlan(state.Tasks, task.Name)
	if err != nil || len(stages) == 0 {
		report(tr("no_config"), "warning")
		return
	}
	state.RunQueue = stages
	state.RunIndex = 0
	state.RunFailed = false
	runNextStage()
}
