<script>
	import PlatformInstall from '$lib/PlatformInstall.svelte';

	// The glow follows the pointer across a card, so each one lights where the
	// cursor is instead of in the middle.
	function glow(event) {
		const card = event.target instanceof Element ? event.target.closest('.feature') : null;
		if (!card) return;
		const rect = card.getBoundingClientRect();
		card.style.setProperty('--cx', `${event.clientX - rect.left}px`);
		card.style.setProperty('--cy', `${event.clientY - rect.top}px`);
	}
</script>

<svelte:head>
	<title>Bento terminal — one project, multi-pane</title>
	<meta
		name="description"
		content="Preview and edit files, review changes, run builds, use a shell, and host coding agents for the project in front of you — one bento layout, no top-level tabs. Go, macOS, Linux and Windows."
	/>
	<link rel="canonical" href="https://starkdroid.github.io/Bento-Terminal/" />
	<meta property="og:type" content="website" />
	<meta property="og:site_name" content="Bento terminal" />
	<meta property="og:title" content="Bento terminal — one project, multi-pane" />
	<meta
		property="og:description"
		content="Preview, edit, review changes, run builds, open a shell, and run a coding agent without leaving the directory."
	/>
	<meta property="og:url" content="https://starkdroid.github.io/Bento-Terminal/" />
	<meta property="og:image" content="https://starkdroid.github.io/Bento-Terminal/og.png" />
	<meta property="og:image:type" content="image/png" />
	<meta property="og:image:width" content="1200" />
	<meta property="og:image:height" content="630" />
	<meta
		property="og:image:alt"
		content="Bento terminal: a multi-pane terminal workspace with file preview, history, build, and shell panes"
	/>
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content="Bento terminal" />
	<meta name="twitter:description" content="One project. Multi-pane." />
	<meta name="twitter:image" content="https://starkdroid.github.io/Bento-Terminal/og.png" />
</svelte:head>

<main id="content">
	<section class="hero" aria-labelledby="title">
		<p class="eyebrow">terminal workspace</p>
		<h1 id="title">
			One project.<br /><em>Multi-pane.</em><span class="caret" aria-hidden="true"></span>
		</h1>
		<p class="lede">
			Preview and edit files, read the tree, commits and working-tree changes, run builds, open a
			shell, and hand the project to a coding agent — without leaving the directory you are in.
		</p>

		<PlatformInstall />
	</section>

	<section aria-label="What it does">
		<h2 class="sr-only">What it does</h2>
		<dl class="features" onpointermove={glow}>
			<div class="feature">
				<dt>Preview &amp; edit</dt>
				<dd>Syntax highlighting, folding, an editor that saves in place, and rename, move, copy, or delete in the tree.</dd>
			</div>
			<div class="feature">
				<dt>Changes</dt>
				<dd>Every modified, staged, untracked, and conflicted path. Open one and the patch follows edits live.</dd>
			</div>
			<div class="feature">
				<dt>Terminal</dt>
				<dd>Any command, run through your own shell inside the project, in tabs you can close. Output wraps, pages, copies on drag, and goes to the agent with ctrl+g.</dd>
			</div>
			<div class="feature">
				<dt>Builds</dt>
				<dd>Detected test, build, and lint commands, one key away.</dd>
			</div>
			<div class="feature">
				<dt>AI panel</dt>
				<dd>Install and run a coding agent beside the preview, with its own keys, mouse, and terminal.</dd>
			</div>
			<div class="feature">
				<dt>Zoom</dt>
				<dd>ctrl+z, or a double click on a box's title, gives any pane the whole screen; the zoom follows focus and restores in place.</dd>
			</div>
		</dl>
	</section>
</main>
