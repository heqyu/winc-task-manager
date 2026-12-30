# Changelog

## 1.0.1

- Use Winc's `dependsOn` / `dependsOrder` keys, stop remaining stages on failure and count each exit once.
- Keep favorites of other projects when refreshing; persist group expansion globally.
- Use PowerShell as the default shell on Windows and ask the user to confirm the command before running.
- Build release binaries with GitHub Actions.

## 1.0.0

- Initial release: sidebar task view for `.winc/run.json` with Favorites, Workspace, run,
  show terminal, go to file, filter and command palette entries.
