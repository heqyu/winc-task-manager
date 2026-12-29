# Task Manager

English · [简体中文](README.zh-CN.md)

List and run the tasks declared in your project's `.winc/run.json` from a dedicated sidebar view,
instead of digging through the drop-down on the terminal panel.

## Requirements

- Winc 0.4.0 or later (sidebar plugin pages). Winc downloads the prebuilt program for your platform
  automatically; no runtime dependencies are needed on your computer.
- Tasks are executed in the terminal Shell configured in Winc.

## Data

The plugin reads `.winc/run.json` and Winc's `config.json` (to find the configured terminal Shell).
It stores favorite task names and the expanded/collapsed state of the two groups in
`winc/task-manager/favorites.json` inside Winc's user configuration directory. It never sends data
to any network service.

## Features

- **Sidebar view**: tasks are grouped under **Favorites** and **Workspace**, each showing its task
  count, with a filter box and automatic reload when `.winc/run.json` changes.
- **Run**: double-click a task or use the Run button. `command`, `args`, `cwd`, `env` and
  `depends_on` are honoured; the command runs in the configured terminal Shell and its output
  appears in the terminal panel. Use **Show Terminal** to return to a running task's tab.
- **Favorites**: a favorite task stays in **Workspace** and is additionally listed under
  **Favorites**. Favorites and the expanded/collapsed state of both groups are saved globally.
- **Go to File**: opens `.winc/run.json` at the task's definition line.
- **Command palette**: `Task Manager: Run Task...` picks a task to run;
  `Task Manager: Refresh Tasks` reloads the configuration.

## License

[MIT](LICENSE)
