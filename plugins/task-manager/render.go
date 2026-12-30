package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func iconButton(id, label, icon, tip string, disabled bool) map[string]any {
	node := map[string]any{
		"type":    "button",
		"id":      id,
		"text":    label,
		"icon":    icon,
		"compact": true,
		"subtle":  true,
		"tooltip": tip,
	}
	if disabled {
		node["disabled"] = true
	}
	return node
}

func toolbarNode() map[string]any {
	name := selectedName()
	favorite := name != "" && contains(state.Favorites, name)
	star := "icons/star.svg"
	if favorite {
		star = "icons/star-filled.svg"
	}
	runTip, termTip, favTip, gotoTip := tr("run"), tr("terminal"), tr("favorite"), tr("goto")
	favLabel := tr("favorite")
	if name != "" {
		runTip = tr("run_tip", "name", name)
		termTip = tr("terminal_tip", "name", name)
		if favorite {
			favLabel = tr("unfavorite")
			favTip = tr("unfavorite_tip", "name", name)
		} else {
			favTip = tr("favorite_tip", "name", name)
		}
		gotoTip = tr("goto_tip", "name", name)
	}
	children := []any{
		iconButton("run", tr("run"), "winc:run", runTip, name == ""),
		iconButton("showterm", tr("terminal"), "winc:terminal", termTip, name == ""),
		iconButton("favorite", favLabel, star, favTip, name == ""),
		iconButton("goto", tr("goto"), "winc:file", gotoTip, name == ""),
		iconButton("refresh", tr("refresh"), "winc:refresh", tr("refresh_tip"), false),
	}
	return map[string]any{
		"type": "box", "id": "toolbar", "direction": "row", "gap": 2, "children": children,
	}
}

func taskTip(task Task) string {
	cwd := task.Cwd
	if cwd == "" {
		cwd = "."
	}
	env := ""
	if len(task.Env) > 0 {
		parts := make([]string, 0, len(task.Env))
		for k, v := range task.Env {
			parts = append(parts, k+"="+v)
		}
		env = "\nEnv: " + strings.Join(parts, ", ")
	}
	deps := ""
	if len(task.DependsOn) > 0 {
		deps = "\nDepends on: " + strings.Join(task.DependsOn, ", ")
	}
	return tr("tip", "line", commandLine(task), "cwd", cwd, "env", env, "deps", deps)
}

func taskEntry(task Task, group string) map[string]any {
	return map[string]any{
		"id":      group + ":" + task.Name,
		"text":    task.Name,
		"tooltip": taskTip(task),
	}
}

func treeNode() map[string]any {
	keyword := strings.ToLower(strings.TrimSpace(state.Filter))
	visible := make([]Task, 0, len(state.Tasks))
	for _, t := range state.Tasks {
		if keyword == "" || strings.Contains(strings.ToLower(t.Name), keyword) ||
			strings.Contains(strings.ToLower(t.Command), keyword) {
			visible = append(visible, t)
		}
	}
	favorites := []any{}
	for _, t := range visible {
		if contains(state.Favorites, t.Name) {
			favorites = append(favorites, taskEntry(t, "fav"))
		}
	}
	groupFav := map[string]any{
		"id": "group:favorites", "text": tr("favorites"), "icon": "winc:folder",
		"expandable": true, "expanded": state.Expanded["favorites"], "items": favorites,
	}
	if len(favorites) > 0 {
		groupFav["count"] = len(favorites)
	}
	workspace := []any{}
	for _, t := range visible {
		workspace = append(workspace, taskEntry(t, "ws"))
	}
	groupWS := map[string]any{
		"id": "group:workspace", "text": tr("workspace"), "icon": "winc:folder",
		"expandable": true, "expanded": state.Expanded["workspace"],
		"count": len(visible), "items": workspace,
	}
	var selected any
	if state.Selected != "" {
		selected = state.Selected
	}
	return map[string]any{
		"type": "tree", "id": "task-tree", "selected": selected,
		"items": []any{groupFav, groupWS},
	}
}

func filterNode() map[string]any {
	return map[string]any{
		"type": "input", "id": "filter", "placeholder": tr("filter"), "value": state.Filter,
	}
}

func renderAll() {
	nodes := []any{toolbarNode(), filterNode(), map[string]any{"type": "separator"}, treeNode()}
	if len(state.Tasks) == 0 {
		nodes = append(nodes, map[string]any{"type": "text", "text": tr("empty"), "muted": true})
	}
	for page := range state.Open {
		sendRaw(map[string]any{
			"jsonrpc": "2.0", "method": "winc/render",
			"params": map[string]any{"page": page, "nodes": nodes},
		})
	}
}

func renderToolbar() {
	node := toolbarNode()
	for page := range state.Open {
		notify("winc/update", map[string]any{"page": page, "id": "toolbar", "node": node})
	}
}

func renderTree() {
	node := treeNode()
	for page := range state.Open {
		notify("winc/update", map[string]any{"page": page, "id": "task-tree", "node": node})
	}
}

func declareCommands() {
	notify("winc/setCommands", map[string]any{"commands": []any{
		map[string]any{"id": "run-task", "title": "Task Manager: Run Task..."},
		map[string]any{"id": "refresh-tasks", "title": "Task Manager: Refresh Tasks"},
	}})
}

func refresh() {
	state.Tasks = loadTasks(state.Workspace)
	names := map[string]bool{}
	for _, t := range state.Tasks {
		names[t.Name] = true
	}
	if !names[taskFromItem(state.Selected)] {
		state.Selected = ""
	}
	renderAll()
}

func toggleFavorite(name string) {
	if contains(state.Favorites, name) {
		kept := make([]string, 0, len(state.Favorites))
		for _, item := range state.Favorites {
			if item != name {
				kept = append(kept, item)
			}
		}
		state.Favorites = kept
	} else {
		state.Favorites = append(state.Favorites, name)
	}
	savePersisted()
	renderAll()
}

func goToFile(name string) {
	if state.Workspace == "" {
		report(tr("no_workspace"), "warning")
		return
	}
	path := runConfigPath(state.Workspace)
	if _, err := os.Stat(path); err != nil {
		report(tr("no_config"), "warning")
		return
	}
	line := 1
	if task, ok := taskByName(name); ok {
		line = task.Line
	}
	notify("winc/openFile", map[string]any{"path": path, "line": line})
}

func showTerminal(name string) {
	if id, ok := state.Running[name]; ok {
		notify("winc/showTerminal", map[string]any{"id": id})
	}
}

func confirmAndRun(name string) {
	task, ok := taskByName(name)
	if !ok {
		return
	}
	items := []any{
		map[string]any{"label": tr("confirm_run", "name", name), "detail": commandLine(task)},
		map[string]any{"label": tr("cancel")},
	}
	request("winc/showPick", map[string]any{"title": tr("confirm_title"), "items": items},
		func(result map[string]any, failure any) {
			if failure != nil || result == nil || intOf(result["index"]) != 0 {
				return
			}
			runTask(name)
		})
}

func pickTask() {
	if len(state.Tasks) == 0 {
		report(tr("no_config"), "warning")
		return
	}
	items := make([]any, 0, len(state.Tasks))
	for _, t := range state.Tasks {
		items = append(items, map[string]any{"label": t.Name, "detail": commandLine(t)})
	}
	tasks := append([]Task(nil), state.Tasks...)
	request("winc/showPick", map[string]any{"title": tr("pick"), "items": items},
		func(result map[string]any, failure any) {
			if failure != nil || result == nil {
				return
			}
			index := intOf(result["index"])
			if index >= 0 && index < int64(len(tasks)) {
				confirmAndRun(tasks[index].Name)
			}
		})
}

func handleClick(params map[string]any) {
	if name := taskFromItem(params["item"]); name != "" {
		item := textOf(params["item"])
		now := time.Now()
		double := state.LastClickItem == item && now.Sub(state.LastClickAt) < doubleClickWindow
		state.LastClickItem = item
		state.LastClickAt = now
		state.Selected = item
		if double {
			renderTree()
			confirmAndRun(name)
		} else {
			renderToolbar()
			renderTree()
		}
		return
	}
	name := selectedName()
	switch textOf(params["id"]) {
	case "run":
		if name != "" {
			confirmAndRun(name)
		}
	case "showterm":
		if name != "" {
			showTerminal(name)
		}
	case "favorite":
		if name != "" {
			toggleFavorite(name)
		}
	case "goto":
		if name != "" {
			goToFile(name)
		}
	case "refresh":
		refresh()
	}
}

func handleChange(params map[string]any) {
	property := textOf(params["property"])
	id := textOf(params["id"])
	if id == "filter" && property == "value" {
		if value, ok := params["value"].(string); ok {
			state.Filter = value
			renderTree()
		}
		return
	}
	item := textOf(params["item"])
	if property == "expanded" && (item == "group:favorites" || item == "group:workspace") {
		if value, ok := params["value"].(bool); ok {
			state.Expanded[strings.TrimPrefix(item, "group:")] = value
			savePersisted()
		}
		return
	}
	if property == "selected" && taskFromItem(params["value"]) != "" {
		state.Selected = textOf(params["value"])
		renderToolbar()
	}
}

func configPath() string {
	var base string
	if os.PathSeparator == '\\' {
		base = os.Getenv("APPDATA")
	} else {
		base = os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, _ := os.UserHomeDir()
			base = filepath.Join(home, ".config")
		}
	}
	if base == "" {
		return ""
	}
	return filepath.Join(base, "winc", "config.json")
}
