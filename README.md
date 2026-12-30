# Winc Task Manager

[简体中文](plugins/task-manager/README.zh-CN.md) · [English](plugins/task-manager/README.md)

Sidebar task manager plugin for [Winc](https://github.com/DEEIX-AI/Winc): lists the tasks in
`.winc/run.json` under **Favorites** and **Workspace**, with run, show terminal, favorite, go to
file and filter actions. Plugin ID: `heqyu.task-manager`.

The plugin source lives in [`plugins/task-manager/`](plugins/task-manager/). Prebuilt binaries for
macOS, Linux and Windows (x64 and arm64) are built from that source by
[`.github/workflows/build.yml`](.github/workflows/build.yml) on each `v*` tag and published on the
corresponding release.

## Install

Install `heqyu.task-manager` from the Winc plugin marketplace, or install this repository from Git
as a development/community plugin. Approve the `process`, `terminals` and `file` permissions when
prompted.

## License

[MIT](LICENSE)
