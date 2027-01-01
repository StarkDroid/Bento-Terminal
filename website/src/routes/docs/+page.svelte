<script>
	import { onMount } from 'svelte';
	import { base } from '$app/paths';
	import BentoMap from '$lib/BentoMap.svelte';
	import CopyCommand from '$lib/CopyCommand.svelte';

	const install =
		'curl -fsSL https://raw.githubusercontent.com/StarkDroid/Bento-Terminal/main/scripts/install.sh | sh';
	const installWindows =
		'irm https://raw.githubusercontent.com/StarkDroid/Bento-Terminal/main/scripts/install.ps1 | iex';

	const sections = [
		{ id: 'install', label: 'Install' },
		{ id: 'shortcuts', label: 'Shortcuts' },
		{ id: 'editing', label: 'Editing' },
		{ id: 'changes', label: 'Changes' },
		{ id: 'terminal', label: 'Terminal' },
		{ id: 'builds', label: 'Builds' },
		{ id: 'ai', label: 'AI' },
		{ id: 'layout', label: 'Layout' },
		{ id: 'releases', label: 'Releases' },
		{ id: 'about', label: 'About' }
	];

	let active = $state('install');

	onMount(() => {
		const pick = () => {
			const id = location.hash.slice(1);
			if (sections.some((section) => section.id === id)) active = id;
		};
		pick();
		window.addEventListener('hashchange', pick);
		return () => window.removeEventListener('hashchange', pick);
	});

	function select(id) {
		active = id;
		history.replaceState(null, '', `#${id}`);
	}

	function onKeydown(event) {
		const index = sections.findIndex((section) => section.id === active);
		let next = index;
		if (event.key === 'ArrowDown' || event.key === 'ArrowRight') {
			next = (index + 1) % sections.length;
		} else if (event.key === 'ArrowUp' || event.key === 'ArrowLeft') {
			next = (index - 1 + sections.length) % sections.length;
		} else if (event.key === 'Home') {
			next = 0;
		} else if (event.key === 'End') {
			next = sections.length - 1;
		} else {
			return;
		}
		event.preventDefault();
		select(sections[next].id);
		document.getElementById(`tab-${sections[next].id}`)?.focus();
	}

	const layout = `╭──────────────────────────╮ ╭────────────────────╮
│ ≡ main.go  + new file    │ │ ≡ Files            │
│  1 │ package main        │ │ ▾ internal         │
│  2 │                     │ │   ≡ ui             │
│  3 │ func main() {       │ ╰────────────────────╯
│  4 │     run()           │ ╭────────────────────╮
│  5 │ }                   │ │ History  Changes   │
│ ↑↓←→ · e edit · ? keys   │ │ ↑1 ↓0 · ● 2        │
╰──────────────────────────╯ ╰────────────────────╯
╭──────────────────────────╮ ╭────────────────────╮
│ ▶ Build         auto     │ │ ▶ Terminal  $SHELL │
│ $ go test ./...          │ │ $ go version       │
│ ✓ done                   │ │ go version go1.23  │
│ ↑↓ pick · enter · ? keys │ │ enter · esc · ?    │
╰──────────────────────────╯ ╰────────────────────╯
 ⎇ main  ↑1 ↓0  ● staged 0  ● unstaged 2`;
</script>

<svelte:head>
	<title>Docs — Bento terminal</title>
	<meta
		name="description"
		content="Install, shortcuts, editing, changes, the terminal, builds, coding agents, layout, and releases for Bento terminal."
	/>
	<link rel="canonical" href="https://starkdroid.github.io/Bento-Terminal/docs/" />
	<meta property="og:type" content="article" />
	<meta property="og:title" content="Docs — Bento terminal" />
	<meta
		property="og:description"
		content="Every part of Bento terminal, one panel at a time: install, shortcuts, editing, changes, terminal, builds, coding agents, layout, releases."
	/>
	<meta property="og:url" content="https://starkdroid.github.io/Bento-Terminal/docs/" />
	<meta property="og:image" content="https://starkdroid.github.io/Bento-Terminal/og.png" />
	<meta property="og:image:width" content="1200" />
	<meta property="og:image:height" content="630" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:image" content="https://starkdroid.github.io/Bento-Terminal/og.png" />
</svelte:head>

<main id="content">
	<div class="docs-head">
		<h1>Docs</h1>
		<p>Install it, learn the keys, and see how the boxes fit together.</p>
	</div>

	<div class="docs-grid">
		<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
		<div
			class="docs-nav"
			role="tablist"
			tabindex="-1"
			aria-label="Documentation sections"
			onkeydown={onKeydown}
		>
			{#each sections as section}
				<button
					type="button"
					role="tab"
					id="tab-{section.id}"
					aria-controls={section.id}
					aria-selected={active === section.id}
					tabindex={active === section.id ? 0 : -1}
					onclick={() => select(section.id)}
				>
					{section.label}
				</button>
			{/each}
		</div>

		<div>
			<div
				class="panel"
				role="tabpanel"
				id="install"
				aria-labelledby="tab-install"
				hidden={active !== 'install'}
			>
				<h2>Install</h2>
				<p>
					Install is the published binary; development is a build from a checkout. Every package
					manager below installs the same release binary, and only the shell the Terminal panel
					runs differs per platform.
				</p>

				<h3>Package managers</h3>
				<pre>npx bento-terminal                 # npm, no global install
npm install -g bento-terminal      # npm, global
brew install StarkDroid/tap/bento  # macOS and Linux
winget install StarkDroid.Bento    # Windows, WinGet
scoop bucket add starkdroid https://github.com/StarkDroid/scoop-bucket
scoop install bento                # Windows, Scoop
choco install bento-terminal       # Windows, Chocolatey
go install github.com/StarkDroid/Bento-Terminal/cmd/bento@latest</pre>
				<p class="muted">
					Linux releases also attach <code>.deb</code> and <code>.rpm</code>
					packages. On Windows, WinGet installs <code>StarkDroid.Bento</code>; Scoop and
					Chocolatey work the same way.
				</p>

				<h3>Direct download</h3>
				<p>
					If you would rather not use a package manager, the installers are the alternative and
					download the same release binary. macOS and Linux: the installer puts the binary in
					<code>~/.local/bin</code>. Add <code>--with-zsh</code> to put that folder on PATH.
				</p>
				<CopyCommand command={install} event="copy-install-sh" />

				<p>
					Windows: run this in Windows Terminal. It downloads <code>bento.exe</code> into
					<code>%LOCALAPPDATA%\bento</code>, adds that folder to your user PATH, and checks that
					the binary runs. Open a new Windows Terminal and type <code>bento</code>.
				</p>
				<CopyCommand command={installWindows} prompt="PS>" event="copy-install-ps1" />

				<h3>Options</h3>
				<ul>
					<li>
						<code>--with-zsh</code> adds the PATH export and a <code>bento</code> function to
						<code>~/.zshrc</code>, without touching your prompt.
					</li>
					<li><code>--no-zsh</code> is the default: the binary only.</li>
					<li>
						<code>--from-source</code> on macOS and Linux, <code>-FromSource</code> on Windows:
						build the checkout instead of downloading a release.
					</li>
					<li>
						<code>BENTO_INSTALL_DIR</code> changes the install directory; on Windows, so does
						<code>-InstallDir</code>.
					</li>
					<li>
						<code>-NoPath</code> installs <code>bento.exe</code> without editing your user PATH.
					</li>
					<li>
						<code>BENTO_REPO</code> points the installer at a fork;
						<code>BENTO_REPO_URL</code> changes the clone URL the source build uses.
					</li>
				</ul>

				<h3>Update</h3>
				<p>
					Use the package manager you installed with. Bento also checks the public GitHub
					releases API on startup: a newer release shows a prompt, and choosing Later keeps a
					<code>u</code> badge in the status bar. Press <code>u</code> to run the update command
					for your install method, or open About with <code>,</code> to see the current version.
					When the command finishes, Bento checks the version on disk and asks before restarting
					itself; if the binary still reports the old version, the terminal shows the command to
					run by hand. Set <code>BENTO_NO_UPDATE_CHECK=1</code> to skip the check.
				</p>
				<pre>brew upgrade bento                              # macOS, Homebrew on Linux
scoop update bento                              # Windows, Scoop
winget upgrade StarkDroid.Bento                 # Windows, WinGet
choco upgrade bento-terminal                    # Windows, Chocolatey
npm install -g bento-terminal@latest            # npm
go install github.com/StarkDroid/Bento-Terminal/cmd/bento@latest
# installer: rerun install.sh or install.ps1, or press u inside Bento</pre>

				<h3>Uninstall</h3>
				<p>
					Remove the binary with the package manager that installed it. For the installer route,
					the binary and the PATH edits are removed separately.
				</p>
				<pre>brew uninstall bento                            # macOS, Homebrew on Linux
brew untap StarkDroid/tap                       # optional, if the tap is unused
scoop uninstall bento                           # Windows, Scoop
winget uninstall StarkDroid.Bento               # Windows, WinGet
choco uninstall bento-terminal                  # Windows, Chocolatey
npm uninstall -g bento-terminal                 # npm
rm "$(go env GOPATH)/bin/bento"                 # Go, macOS and Linux</pre>
				<p>
					Installer: delete <code>~/.local/bin/bento</code> on macOS and Linux, or
					<code>%LOCALAPPDATA%\bento</code> on Windows. If you installed with
					<code>--with-zsh</code>, remove the block between
					<code># &gt;&gt;&gt; bento &gt;&gt;&gt;</code> and
					<code># &lt;&lt;&lt; bento &lt;&lt;&lt;</code> from <code>~/.zshrc</code>. On Windows,
					also remove the <code>bento</code> folder from your user PATH.
				</p>
				<p class="muted">
					Optional: recent projects and per-project positions live in
					<code>~/Library/Application Support/bento</code> on macOS,
					<code>~/.config/bento</code> on Linux, and <code>%APPDATA%\bento</code> on Windows.
					Delete that folder to start clean.
				</p>

				<h3>Develop</h3>
				<p>macOS and Linux:</p>
				<pre>go test ./...
make build
./bento
sh scripts/install.sh --from-source</pre>
				<p>Windows, in Windows Terminal:</p>
				<pre>go test ./...
go build -o bento.exe ./cmd/bento
.\bento.exe
.\scripts\install.ps1 -FromSource</pre>
				<p>
					<code>go run ./cmd/bento</code> is the quickest loop anywhere: it compiles to a temp
					directory, so PATH and the checkout stay untouched. <code>--from-source</code> and
					<code>-FromSource</code> install the checkout itself, which is how a branch is tried
					before a release exists. <code>go install ./cmd/bento</code> also works, but writes to
					<code>go env GOPATH</code>'s <code>bin</code>, which may not be on PATH.
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="shortcuts"
				aria-labelledby="tab-shortcuts"
				hidden={active !== 'shortcuts'}
			>
				<h2>Shortcuts</h2>
				<div class="key-grid">
					<div>
						<h3>Anywhere</h3>
						<table>
							<tbody>
								<tr><th><kbd>tab</kbd> <kbd>shift+tab</kbd></th><td>Next or previous box</td></tr>
								<tr><th><kbd>ctrl+x</kbd> <kbd>1</kbd>–<kbd>6</kbd></th><td>Jump straight to Main, AI, Files, History, Build, or Terminal; bare numbers do the same in panes without a text input</td></tr>
								<tr><th><kbd>ctrl+z</kbd></th><td>Expand the focused box, or restore the layout</td></tr>
								<tr><th><kbd>ctrl+p</kbd></th><td>Find a file in the project</td></tr>
								<tr><th><kbd>ctrl+f</kbd></th><td>Find in the open file</td></tr>
								<tr><th><kbd>ctrl+a</kbd></th><td>Open or close the AI panel</td></tr>
								<tr><th><kbd>ctrl+r</kbd></th><td>Open a recent project</td></tr>
								<tr><th><kbd>?</kbd></th><td>Commands for this box</td></tr>
								<tr><th><kbd>,</kbd></th><td>Settings, version, and links</td></tr>
								<tr><th><kbd>q</kbd></th><td>Quit</td></tr>
							</tbody>
						</table>
						<h3>Main</h3>
						<table>
							<tbody>
								<tr><th><kbd>↑</kbd> <kbd>↓</kbd> <kbd>←</kbd> <kbd>→</kbd></th><td>Move the caret</td></tr>
								<tr><th><kbd>pgup</kbd> <kbd>pgdown</kbd></th><td>Page the preview</td></tr>
								<tr><th><kbd>[</kbd> <kbd>]</kbd></th><td>Fold or unfold a block</td></tr>
								<tr><th><kbd>e</kbd></th><td>Edit; <kbd>ctrl+s</kbd> saves</td></tr>
								<tr><th><kbd>esc</kbd></th><td>Close the file preview</td></tr>
								<tr><th><kbd>n</kbd> or <kbd>+</kbd></th><td>New file</td></tr>
								<tr><th><kbd>s</kbd></th><td>Highlighting on or off</td></tr>
							</tbody>
						</table>
					</div>
					<div>
						<h3>Files</h3>
						<table>
							<tbody>
								<tr><th><kbd>enter</kbd></th><td>Open a file or folder</td></tr>
								<tr><th><kbd>R</kbd></th><td>Rename the selection</td></tr>
								<tr><th><kbd>m</kbd> <kbd>y</kbd></th><td>Move or copy it to another path</td></tr>
								<tr><th><kbd>d</kbd></th><td>Delete it after a confirmation</td></tr>
							</tbody>
						</table>
						<h3>History</h3>
						<table>
							<tbody>
								<tr><th><kbd>←</kbd> <kbd>→</kbd></th><td>History or Changes</td></tr>
								<tr><th><kbd>enter</kbd></th><td>Show the commit or patch</td></tr>
							</tbody>
						</table>
						<h3>Build</h3>
						<table>
							<tbody>
								<tr><th><kbd>enter</kbd></th><td>Run the selected command</td></tr>
								<tr><th><kbd>a</kbd></th><td>Automatic or manual list</td></tr>
								<tr><th><kbd>r</kbd> <kbd>c</kbd></th><td>Rerun or cancel</td></tr>
							</tbody>
						</table>
						<h3>Terminal</h3>
						<table>
							<tbody>
								<tr><th><kbd>enter</kbd></th><td>Run the line</td></tr>
								<tr><th><kbd>ctrl+t</kbd> <kbd>ctrl+w</kbd></th><td>New shell tab or close this one</td></tr>
								<tr><th><kbd>ctrl+n</kbd> <kbd>ctrl+p</kbd></th><td>Next or previous shell tab</td></tr>
								<tr><th><kbd>ctrl+c</kbd></th><td>Stop the command</td></tr>
								<tr><th><kbd>↑</kbd> <kbd>↓</kbd></th><td>Earlier commands</td></tr>
								<tr><th><kbd>pgup</kbd> <kbd>pgdown</kbd></th><td>Scroll the output</td></tr>
								<tr><th>drag</th><td>Select output; releasing copies it</td></tr>
								<tr><th>double click</th><td>Select and copy the word under the pointer</td></tr>
								<tr><th><kbd>ctrl+g</kbd></th><td>Send the selection or last command block to the AI agent</td></tr>
								<tr><th><kbd>ctrl+z</kbd></th><td>Expand the Terminal box</td></tr>
								<tr><th><kbd>esc</kbd></th><td>Clear, then back to Build</td></tr>
							</tbody>
						</table>
						<h3>AI</h3>
						<table>
							<tbody>
								<tr><th><kbd>↑</kbd> <kbd>↓</kbd></th><td>Pick an agent</td></tr>
								<tr><th><kbd>enter</kbd></th><td>Start or install it</td></tr>
								<tr><th><kbd>r</kbd></th><td>Rescan installed agents</td></tr>
								<tr><th><kbd>ctrl+\</kbd></th><td>Detach from a session</td></tr>
							</tbody>
						</table>
					</div>
				</div>
				<p class="muted">
					In the Terminal panel every printable key goes to the prompt, including <kbd>q</kbd>;
					<kbd>tab</kbd> still moves between boxes. While editing, printable keys type. The about
					overlay from <kbd>,</kbd> also carries chips for the project on GitHub, the command
					list, quit, and close; a click runs one.
				</p>
				<p class="muted">
					While an agent session runs, keys go to the agent. <kbd>tab</kbd>,
					<kbd>shift+tab</kbd>, <kbd>ctrl+x</kbd> then <kbd>1</kbd>–<kbd>6</kbd>, <kbd>ctrl+z</kbd>,
					and <kbd>ctrl+a</kbd> still belong to Bento, so you can switch boxes or expand the panel
					without the mouse; bare numbers reach the agent
					instead. <kbd>ctrl+\</kbd> detaches and gives					Bento every key back. Dragging over the agent's screen selects text with cell
					precision and copies it on release, and a double click copies the word under the
					pointer. Clicking inside the agent's screen is forwarded to it when the
					agent asked for mouse reporting.
				</p>
				<p class="muted">
					<kbd>ctrl+p</kbd> filters the project's files as you type; <kbd>enter</kbd> opens the
					selection. <kbd>ctrl+f</kbd> finds in the open file; <kbd>enter</kbd> or <kbd>↑</kbd>
					<kbd>↓</kbd> steps through matches, <kbd>esc</kbd> closes.
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="editing"
				aria-labelledby="tab-editing"
				hidden={active !== 'editing'}
			>
				<h2>Editing</h2>
				<div class="panel-map">
					<BentoMap pane="main" />
				</div>
				<p>
					<kbd>e</kbd> edits the open text file and <kbd>ctrl+s</kbd> saves it. Arrows move the
					caret, <kbd>enter</kbd> splits a line, <kbd>backspace</kbd> and <kbd>delete</kbd> remove
					and join lines, <kbd>home</kbd> and <kbd>end</kbd> jump within a line, and
					<kbd>tab</kbd> inserts four spaces. Printable keys type.
				</p>
				<p>
					The file's tab shows <code>●</code> while the buffer differs from the file,
					<code>✓</code> after a save, and <code>save failed</code> when the write fails.
					<kbd>esc</kbd> leaves the editor and keeps unsaved text in the preview, where
					<kbd>ctrl+s</kbd> still saves it.
				</p>
				<p>
					The <code>+ new file</code> tab, or <kbd>n</kbd>, opens a path prompt and puts the new
					file straight into the editor; parent directories are created. Every write stays
					inside the project. A binary file, a commit, and a patch are read-only.
				</p>
				<p>
					The Files panel can also manage the tree: <kbd>R</kbd> renames, <kbd>m</kbd> moves,
					<kbd>y</kbd> copies, and <kbd>d</kbd> deletes after a confirmation. Destinations are
					project-relative, directories copy recursively, and an existing path is never
					overwritten. A rename or move keeps the preview on the file.
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="changes"
				aria-labelledby="tab-changes"
				hidden={active !== 'changes'}
			>
				<h2>Changes</h2>
				<div class="panel-map">
					<BentoMap pane="history" />
				</div>
				<p>
					History's <strong>Changes</strong> tab lists every path git reports, in order, with its
					two porcelain columns. <kbd>enter</kbd> or a click opens the patch in Main; the title
					carries the path and the added and removed line counts, and the patch reloads as the file
					changes while it is open. The tab title carries the number of changed paths.
				</p>
				<pre>M   staged             M   unstaged
MM  staged and unstaged
A   added              ??  untracked
R   renamed, old → new
UU  unmerged</pre>
				<p>
					Staged and unstaged changes are shown together, and an untracked file gets a generated
					new-file patch. A clean tree says so.
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="terminal"
				aria-labelledby="tab-terminal"
				hidden={active !== 'terminal'}
			>
				<h2>Terminal</h2>
				<div class="panel-map">
					<BentoMap pane="build" />
				</div>
				<p>
					The <strong>Terminal</strong> panel sits beside Build in the bottom row and runs a typed
					line through your shell inside the project root: <code>$SHELL -c</code>, falling back to
					<code>/bin/sh</code>, on macOS and Linux; <code>%COMSPEC% /C</code>, falling back to
					<code>cmd.exe</code>, on Windows. <kbd>enter</kbd> runs, <kbd>↑</kbd> <kbd>↓</kbd> recall
					earlier lines, <kbd>esc</kbd> clears the prompt and then moves focus to Build, and
					<kbd>ctrl+c</kbd> stops a running command or clears the prompt.
				</p>
				<p>
					Each shell has its own tab, input, history, and scrollback. <kbd>ctrl+t</kbd> opens a new
					shell, <kbd>ctrl+w</kbd> closes the current one, and <kbd>ctrl+n</kbd> and
					<kbd>ctrl+p</kbd> (or the numbered tabs and <code>+</code>) switch between them. Closing
					the last tab clears it instead of removing the panel. The number of tabs is capped to
					what the pane can actually show at the current window width: the <code>+</code> tab goes
					dim when it is full, and widening the window or closing a tab frees a slot. Only one
					command runs at a time, so starting one stops the previous command.
				</p>
				<p>
					Output is captured as text: colour and cursor sequences are dropped, long lines wrap
					instead of being cut off, and a clear-screen sequence (or a <code>clear</code> /
					<code>cls</code> command) wipes the terminal buffer instead of touching Bento's own
					screen. <kbd>pgup</kbd> and <kbd>pgdown</kbd> page through the scrollback. Drag over the
					output to select text; releasing copies it with the system clipboard tool, or an OSC52
					escape when there is none. <kbd>ctrl+g</kbd> sends the selection, or the last command
					block when nothing is selected, to the running AI agent without submitting it. The
					scrollback is separate from the Build output and the AI install log, and starting a
					command stops the previous one.
				</p>
				<p>
					Full-screen programs such as <code>vim</code> or <code>top</code> are not supported in
					Build or Terminal; the Terminal is for one-shot commands. Pipes, globs, and builtins work
					because the line goes through your shell. For a full-screen coding agent, use the
					<a href="{base}/docs/#ai">AI panel</a>.
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="builds"
				aria-labelledby="tab-builds"
				hidden={active !== 'builds'}
			>
				<h2>Builds</h2>
				<div class="panel-map">
					<BentoMap pane="build" />
				</div>
				<p>Automatic mode reads the project and offers:</p>
				<ul>
					<li><code>package.json</code> scripts, <code>Makefile</code> targets, and <code>gradlew</code> tasks</li>
					<li><code>go.mod</code>: test, build, and vet; <code>Cargo.toml</code>: test, build, check, and run</li>
					<li><code>pyproject.toml</code>: <code>python -m pytest</code>, and a build when one is declared</li>
				</ul>
				<p>
					<kbd>a</kbd> switches to a shorter manual list, <kbd>enter</kbd> runs the selected
					command, <kbd>r</kbd> reruns it, and <kbd>c</kbd> cancels the process group. Build has two
					tabs: <strong>Commands</strong> and <strong>Output</strong>. <kbd>←</kbd> and
					<kbd>→</kbd> switch tabs, and running a command jumps to Output automatically.
				</p>
				<p>
					Detected commands run directly, without a shell, so pipes, globs, and builtins belong in
					the Terminal panel beside it.
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="ai"
				aria-labelledby="tab-ai"
				hidden={active !== 'ai'}
			>
				<h2>AI panel</h2>
				<p>
					<kbd>ctrl+a</kbd> opens the AI panel in the right half of Main, so the preview and the
					agent split the box evenly. It finds the coding-agent CLIs already on your PATH and lists
					them first; everything else is one key from being installed. The catalogue is Claude Code,
					OpenCode, Gemini CLI, Codex CLI, GitHub Copilot CLI, Crush, Aider, and Cursor CLI.
				</p>
				<ul>
					<li><strong>● Name, ready:</strong> installed and ready to run.</li>
					<li><strong>○ Name, install:</strong> not on PATH yet; <kbd>enter</kbd> runs its installer in the panel.</li>
				</ul>
				<p>
					<kbd>↑</kbd> <kbd>↓</kbd> pick an agent, <kbd>enter</kbd> starts an installed one or
					installs a missing one, <kbd>r</kbd> rescans PATH, and <kbd>esc</kbd> returns to the
					preview. While an agent runs, the mouse wheel and clicks inside its screen are forwarded
					to it; agents without mouse reporting receive <kbd>pgup</kbd> and <kbd>pgdn</kbd> so
					their conversation still scrolls. Install output streams into the panel; <kbd>esc</kbd>
					cancels a running install and closes the log afterwards. A successful install rescans and
					the title shows how many agents are ready.
				</p>
				<p>
					A session runs on a real pseudo-terminal with its own terminal emulator, so the agent
					draws its own interface and keeps working the way it does in a normal terminal. Keys go
					to the agent while the panel is focused, but the pane shortcuts still work:
					<kbd>tab</kbd>, <kbd>shift+tab</kbd>, <kbd>ctrl+x</kbd> then <kbd>1</kbd>–<kbd>6</kbd>,
					<kbd>ctrl+z</kbd> to expand, and
					<kbd>ctrl+a</kbd> leave the panel, so the mouse is never required. <kbd>ctrl+\</kbd>
					detaches: the session closes, Bento's footer comes back, and <kbd>q</kbd> quits again. The
					status bar shows the agent and the detach hint while a session runs.
				</p>
				<p class="muted">
					The panel resizes the pseudo-terminal and its emulator together when the window changes.
					Closing Bento ends the agent's process group.
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="layout"
				aria-labelledby="tab-layout"
				hidden={active !== 'layout'}
			>
				<h2>Layout</h2>
				<pre class="diagram">{layout}</pre>
				<ul>
					<li><strong>Main:</strong> the open file, commit, or patch, with the source caret; the AI panel shares this box.</li>
					<li><strong>Files:</strong> the project tree, with hidden and vendor folders skipped.</li>
					<li><strong>History:</strong> commits on the branch and the working-tree changes, as tabs.</li>
					<li><strong>Build and Terminal:</strong> detected commands on the left and your shell on the right, both always visible.</li>
					<li><strong>AI:</strong> <kbd>ctrl+a</kbd> splits Main in half and hosts a coding agent.</li>
				</ul>
				<p>
					Click a box or a tab label to focus and switch; a click in Main puts the caret on that
					line and toggles a fold marker. The wheel scrolls the box under the pointer.
					<kbd>ctrl+z</kbd> expands the focused box to the whole screen, and a double click on a
					box's title bar does the same; <kbd>tab</kbd> keeps cycling boxes while expanded, and the
					expanded pane follows. Focus starts
					on Files, <kbd>tab</kbd> cycles the boxes, and the window needs at least 72 × 22 cells.
					The AI panel joins the cycle only while it is open.
				</p>
				<p class="muted">
					Each pane's number is shown at the right of its title bar. On macOS,
					<kbd>alt</kbd>+digit only reaches Bento as a meta key when the terminal is set to
					“Use Option as Meta key” (Terminal, iTerm2); otherwise Option+1 types <code>¡</code>.
					<kbd>ctrl+x</kbd> then the number works in every terminal, and Windows Terminal and
					Linux terminals also send alt+digit by default.
				</p>
				<p>
					Bento remembers the projects you open, the file you were reading, and the caret and
					scroll in that file. Starting <code>bento</code> in a project restores them by default;
					<kbd>ctrl+r</kbd> lists recent projects and switches to one in place, saving the current
					workspace first.
				</p>
				<p class="muted">
					Missing git, an empty tree, no detected commands, and a clean working tree each say so
					in place.
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="releases"
				aria-labelledby="tab-releases"
				hidden={active !== 'releases'}
			>
				<h2>Releases</h2>
				<p>
					A release is a tagged <code>vX.Y.Z</code> GitHub release with a binary for each
					platform and a checksum file. The installer picks the right asset and checks it before
					replacing your copy; only when one is missing, or when you ask for a source build, does
					it build with Go.
				</p>
				<pre>bento_darwin_arm64
bento_darwin_amd64
bento_linux_arm64
bento_linux_amd64
bento_windows_amd64.exe
bento_windows_arm64.exe
SHA256SUMS</pre>
				<p>
					Notes are the changelog from each merged pull request, so a release page reads as a
					short list of what changed. Every merged pull request publishes a release: a feature
					bumps the minor version, a fix or chore bumps the patch, and a breaking change bumps the
					major (the minor while the project is 0.x).
				</p>
				<p>
					<a href="https://github.com/StarkDroid/Bento-Terminal/releases/latest">Latest release →</a>
				</p>
			</div>

			<div
				class="panel"
				role="tabpanel"
				id="about"
				aria-labelledby="tab-about"
				hidden={active !== 'about'}
			>
				<h2>About</h2>
				<p>
					Bento is a single Go binary built on <a
						href="https://github.com/charmbracelet/bubbletea">Bubble Tea</a
					>, <a href="https://github.com/charmbracelet/lipgloss">Lip Gloss</a>, and <a
						href="https://github.com/alecthomas/chroma">Chroma</a
					>. It draws its own lagoon palette, so your terminal theme does not change how it looks.
				</p>
				<p>
					It runs in the macOS Terminal and Windows Terminal, with Menlo or SF Mono on macOS and
					Cascadia Mono or Consolas on Windows: rounded boxes, no Nerd Font, no braille spinners.
					Linux uses the same build. Every platform gets the same panes, keys, AI panel, and
					features; only the shell the Terminal panel runs and the installer differ. MIT licensed,
					contributions welcome.
				</p>
				<p>
					<a href="https://github.com/StarkDroid/Bento-Terminal">Source on GitHub →</a>
				</p>
			</div>
		</div>
	</div>
</main>
