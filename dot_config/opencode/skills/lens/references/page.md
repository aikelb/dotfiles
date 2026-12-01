# The review page

Copy [`../pin-page.html`](../pin-page.html) to a local file outside the project checkout (the
system temporary directory, or the session's scratch directory), fill it, and give the user its
path. Keep its theme and reader script. Do not load anything else into the page.

## Placeholders

Fill every one; none may remain in the output.

| Placeholder | Content |
|---|---|
| `LANG` | Language tag, e.g. `en` |
| `TITLE`, `CONTEXT` | Plain text: what was reviewed, one sentence of context |
| `GLANCE_HEADING`, `MAP_HEADING`, `FINDINGS_HEADING`, `VERIFICATION_HEADING` | Plain text. A heading states the takeaway where it can ("Ready to merge, with three deploy gates") |
| `VERDICT_LABEL`, `VERDICT`, `SCOPE_LABEL`, `SCOPE` | Plain text |
| `SUMMARY` | Plain text: why, and the most important consequence |
| `SCORECARD`, `MAP`, `FINDINGS`, `VERIFICATION` | HTML, using the components below |
| `SOURCES` | Plain text for the footer: range, commit IDs, coverage, date |

Escape repository content and user input everywhere, including inside the HTML slots.

## Components

**Scorecard**: one row per area, all seven, in this order: Architecture, Reuse, Performance,
Security, Data & config, Runtime & handover, Tests. The state is `ok`, `watch`, `risk`, or `na`
(not touched). Link to the first related finding when there is one.

```html
<a class="area risk" href="#f1"><b>Security</b><span class="state risk">risk</span><span>No security headers; API docs public</span></a>
<div class="area na"><b>Performance</b><span class="state na">not touched</span><span>No queries or hot paths changed</span></div>
```

**Flow**: one block per main flow, three at most. The node classes are `new`, `touched`, and
`existing`. A `<small>` holds the file or a short note. Add the legend once.

```html
<div class="flowmap">
  <p class="flow-title">Sign-in</p>
  <ol>
    <li class="existing">SPA login<small>web/src/auth</small></li>
    <li class="new">POST /auth/login<small>http/auth.go</small></li>
    <li class="touched">sessions<small>auth/sessions.go</small></li>
    <li class="existing">Postgres</li>
  </ol>
</div>
<p class="legend"><span class="chip new">new</span><span class="chip touched">touched</span><span class="chip existing">existing</span></p>
```

**Inventories and similar code**: ordinary tables inside `.tablewrap`, up to six columns, with a
`<caption>` naming the inventory. An empty inventory is one line: `<p class="muted">Env vars:
none.</p>`. Use `.chip` for row states (`new`, `touched`, `existing`) and `.state` for verdicts
(`ok` = same, `watch` = deliberately different, `risk` = drift).

**Plan vs. delivered**: a table with three columns (item, status, note). The status chips are
`.state.ok` for delivered, `.state.risk` for missing, and `.state.watch` for extra.

**Findings**: the label classes are `fix`, `decision`, `simplify`, and `follow`. The `id` is
`f<number>` so the scorecard can link to it.

```html
<article class="finding fix" id="f1">
  <h3><span class="fid">1</span><span class="lbl fix">fix before deploying</span>No browser security headers<span class="chip area-chip">security</span></h3>
  <p class="where">backend/internal/http/server.go:75</p>
  <p>Scenario …</p>
  <p><b>Impact:</b> …</p>
  <p><b>Fix:</b> … Expected: …</p>
</article>
```

Follow-ups can share a compact list instead of a card each: `<ul class="finding-list">` with an
`<li id="f6"><span class="fid">6</span> …</li>` per item.

Use `.note` or `.warn` only when they clarify an important point, and `.steps` for the
next-actions list.

## Checks before handing over

- No `{{` remains in the file.
- Every finding number cited in the scorecard or the map exists.
- Every inventory appears, even when empty.
- The page reads correctly in both light and dark themes (the theme handles it, as long as no
  colors are hard-coded).
