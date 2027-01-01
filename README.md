![Bento terminal — one project, multi-pane](assets/banner.png)

Bento terminal is a full-screen workspace for one project, in the terminal: preview and edit files, read the tree, commits and working-tree changes, run builds, open a shell, and run a coding agent beside the preview — all in one keyboard-first bento layout. It is written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and runs in the macOS Terminal or Windows Terminal (Menlo, SF Mono, Cascadia Mono; no Nerd Font).

[![Bento terminal — Featured on Product Hunt](https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1321479&theme=light)](https://www.producthunt.com/posts/bento-terminal)

[![CI](https://img.shields.io/github/actions/workflow/status/StarkDroid/Bento-Terminal/ci.yml?branch=main&style=flat-square&label=build)](https://github.com/StarkDroid/Bento-Terminal/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/StarkDroid/Bento-Terminal?style=flat-square)](https://github.com/StarkDroid/Bento-Terminal/releases/latest)
[![npm](https://img.shields.io/badge/npm-bento--terminal-CB3837?style=flat-square&logo=npm&logoColor=white)](https://www.npmjs.com/package/bento-terminal)
[![Homebrew](https://img.shields.io/badge/homebrew-StarkDroid%2Ftap%2Fbento-FBB040?style=flat-square&logo=homebrew&logoColor=white)](https://github.com/StarkDroid/homebrew-tap)
[![Scoop](https://img.shields.io/badge/scoop-bento-2B2B2B?style=flat-square)](https://github.com/StarkDroid/scoop-bucket)
[![WinGet](https://img.shields.io/badge/winget-StarkDroid.Bento-0078D4?style=flat-square)](https://github.com/microsoft/winget-pkgs/tree/master/manifests/s/StarkDroid/Bento)
[![Linux packages](https://img.shields.io/badge/packages-deb%20%7C%20rpm-5FB3C4?style=flat-square)](https://github.com/StarkDroid/Bento-Terminal/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/StarkDroid/Bento-Terminal?style=flat-square)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/StarkDroid/Bento-Terminal.svg)](https://pkg.go.dev/github.com/StarkDroid/Bento-Terminal)
[![License](https://img.shields.io/github/license/StarkDroid/Bento-Terminal?style=flat-square)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows?style=flat-square)](https://github.com/StarkDroid/Bento-Terminal)
[![Stars](https://img.shields.io/github/stars/StarkDroid/Bento-Terminal?style=flat-square)](https://github.com/StarkDroid/Bento-Terminal/stargazers)
[![Issues](https://img.shields.io/github/issues/StarkDroid/Bento-Terminal?style=flat-square)](https://github.com/StarkDroid/Bento-Terminal/issues)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome?style=flat-square)](https://github.com/StarkDroid/Bento-Terminal/pulls)

**Site** [starkdroid.github.io/Bento-Terminal](https://starkdroid.github.io/Bento-Terminal/) · **Docs** [install, keys, layout](https://starkdroid.github.io/Bento-Terminal/docs/) · **Releases** [latest](https://github.com/StarkDroid/Bento-Terminal/releases/latest)

## Install

Bento ships as a native binary for macOS, Linux, and Windows. Every route below
installs the same release binary.

| Source | Install |
| --- | --- |
| npm / npx | `npx bento-terminal` or `npm install -g bento-terminal` |
| Homebrew | `brew install StarkDroid/tap/bento` |
| Scoop | `scoop bucket add starkdroid https://github.com/StarkDroid/scoop-bucket` then `scoop install bento` |
| WinGet | `winget install StarkDroid.Bento` |
| Chocolatey | `choco install bento-terminal` |
| Go | `go install github.com/StarkDroid/Bento-Terminal/cmd/bento@latest` |
| Linux packages | `.deb` or `.rpm` from [releases](https://github.com/StarkDroid/Bento-Terminal/releases/latest) |

Then run `bento` inside any project. With no argument it uses the current
directory; `bento <dir>` opens another one.

### Direct download

If you would rather not use a package manager, the install scripts are the
alternative:

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/StarkDroid/Bento-Terminal/main/scripts/install.sh | sh
```

Windows, in Windows Terminal:

```powershell
irm https://raw.githubusercontent.com/StarkDroid/Bento-Terminal/main/scripts/install.ps1 | iex
```

The Unix installer puts the binary in `~/.local/bin`; `--with-zsh` also adds that folder to PATH. The Windows installer puts `bento.exe` in `%LOCALAPPDATA%\bento` and adds it to your user PATH, so a new Windows Terminal finds `bento`. Flags, install directories, and the source-build path are in the [install docs](https://starkdroid.github.io/Bento-Terminal/docs/#install).

## Updates

Bento checks the public GitHub releases API on startup. If a newer release
exists, it shows an update prompt. Choose **Later** to keep a `u` badge in the
status bar; press `u` to run the update command for your install method
(Homebrew, Scoop, WinGet, Chocolatey, npm, Go, or the installer). The About
overlay (`,`) shows the current version and the update command. When the command
finishes, Bento checks the version on disk and asks before restarting itself.
If the binary still reports the old version, the terminal shows the command to
run by hand. Set `BENTO_NO_UPDATE_CHECK=1` to skip the check.

Or update with the package manager you installed with:

```sh
brew upgrade bento                              # macOS, Homebrew on Linux
scoop update bento                              # Windows, Scoop
winget upgrade StarkDroid.Bento                 # Windows, WinGet
choco upgrade bento-terminal                    # Windows, Chocolatey
npm install -g bento-terminal@latest            # npm
go install github.com/StarkDroid/Bento-Terminal/cmd/bento@latest
```

## Uninstall

Use the package manager that installed Bento:

```sh
brew uninstall bento              # macOS, Homebrew on Linux
scoop uninstall bento             # Windows, Scoop
winget uninstall StarkDroid.Bento # Windows, WinGet
choco uninstall bento-terminal    # Windows, Chocolatey
npm uninstall -g bento-terminal   # npm
```

For the other routes, remove the binary:

```sh
rm "$(go env GOPATH)/bin/bento"   # go install
rm ~/.local/bin/bento             # install.sh on macOS and Linux
```

On Windows, delete `%LOCALAPPDATA%\bento` and remove that folder from your user
PATH. If `install.sh` ran with `--with-zsh`, delete the `# >>> bento >>>` block
from `~/.zshrc`.

Recent projects and per-project positions live in
`~/Library/Application Support/bento` on macOS, `~/.config/bento` on Linux, and
`%APPDATA%\bento` on Windows. Delete that folder to start clean.

## What it does

- **Preview and edit.** Highlighting, folding, and a save in place.
- **Every change.** Modified, staged, untracked, and conflicted paths, with patches. Click a path (or press `enter`) to open its diff in Main; the title counts added and removed lines and the patch reloads as the file changes.
- **Your shell, in tabs.** Any command, run inside the project; `ctrl+t` opens another shell tab with its own history and scrollback, and `ctrl+w` closes it. Long output wraps and pages with `pgup`/`pgdown`, a clear sequence or `clear` wipes the buffer, dragging selects text and copies it on release, and `ctrl+g` sends the selection (or the last command block) to the running AI agent. Tabs are capped to what the pane can show, so widen the window or close one to add more.
- **Files, handled.** `R` renames, `m` moves, `y` copies, and `d` deletes from the tree; a delete asks first.
- **Builds without setup.** Detected tests, builds, and lint commands, with Commands and Output tabs.
- **Coding agents.** `ctrl+a` lists Claude Code, OpenCode, Gemini CLI, Codex CLI, Copilot, Crush, Aider, and Cursor; install one or start it beside the preview.

- **Jump straight there.** `1`–`6` focus Main, AI, Files, History, Build, and Terminal; `ctrl+x` then a number does the same while you are typing in the terminal, an agent session, or the editor, and `tab` still walks the layout.
- **Expand a box.** `ctrl+z`, or a double click on a box's title bar, fills the screen with the focused box; it follows focus, and the same keys restore the layout.
- **Find fast.** `ctrl+p` filters the project's files; `ctrl+f` searches the open file.
- **Pick up where you left off.** Bento remembers recent projects, reopens the file you were reading, and keeps its caret and scroll.

Every build ships the same panes, keys, and behaviour. Only the shell the Terminal panel runs (`$SHELL` on macOS and Linux, `%COMSPEC%` on Windows) and the installer differ per platform.

Search, editing, changes, the terminal, build detection, coding agents, shortcuts, mouse, and layout are in the [docs](https://starkdroid.github.io/Bento-Terminal/docs/).

## Develop

macOS and Linux:

```sh
go test ./...
make build
./bento
sh scripts/install.sh --from-source   # install the checkout, not the release
```

Windows, in Windows Terminal:

```powershell
go test ./...
go build -o bento.exe ./cmd/bento
.\bento.exe
.\scripts\install.ps1 -FromSource     # install the build so `bento` works
```

`go run ./cmd/bento` is the quickest loop on any platform; it runs from a temp directory and touches neither PATH nor the repository. Cross-compile with `make darwin-arm64`, `make darwin-amd64`, `make linux-arm64`, `make linux-amd64`, `make windows-amd64`, and `make windows-arm64`; without `make`, use `go build -o dist\bento_windows_amd64.exe ./cmd/bento`.

The site lives in `website/`; [its README](website/README.md) covers the build. Issues and pull requests are welcome.

Privacy: the app has no telemetry. The website uses privacy-friendly GoatCounter analytics without cookies; see the [privacy page](https://starkdroid.github.io/Bento-Terminal/privacy/).

## License

MIT. Copyright 2026 Trishiraj. See [LICENSE](LICENSE).
