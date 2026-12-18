---
name: herdr-fleet
description: >
  Orchestrate agents in herdr-core (`hc`) terminals from any harness or model (Claude Code, OpenCode):
  dispatch tasks to OpenCode workers (latest OpenAI Terra/Sol, medium; Command
  Code as fallback; zero retention) and verify them. Use when the user asks to offload,
  dispatch, fan out or orchestrate work across terminals or panes, or asks about the herd. Workers get
  only exact granted paths, never secrets; private work only to OpenAI workers, or to
  Command Code when the user grants it; one action per confirmation; never answer
  trust/permission/usage dialogs.
---

## Who is the orchestrator

The orchestrator is the session the user is talking to directly and that loaded
this skill to dispatch work: it can be any harness (Claude Code,
OpenCode…) on any model the user picked. Nothing in this skill is tied to Claude.

- **Orchestrator:** your current task came from the user, not with the
  `[herdr-fleet task]` marker. You follow the whole skill. Your own terminal is
  `$HC_TERMINAL_ID`: never dispatch to it, never read it as a worker.
- **Worker:** your current task starts with `[herdr-fleet task]` (sent by an
  orchestrator through `hc send`). You are NOT the orchestrator: do
  not dispatch, start or prompt agents. You may only touch the exact paths
  listed in your task prompt; anything else — including reading — is
  forbidden. If you need more, stop and ask in your reply.

## User governance rules (non-negotiable)

1. **Disk access — who may touch what.**
   - **The orchestrator session** (whatever harness and model the user chose
     for it) may read and write the disk as needed for the task, under its own
     harness's permission mode (Claude Code permission mode, OpenCode
     `permission` config). No extra per-read
     confirmation is required by this skill. The worker tiers below apply to
     workers only, even when the orchestrator runs the same model.
   - **Command Code workers** (`commandcode/…`, and any other non-OpenAI,
     non-Claude model) are untrusted: we don't know what these models do, or
     how readily they try to work around limits. Default is **no filesystem
     access** beyond their task allowlist, as set by the **Sandbox Session**
     skill: exact paths, no shell, no search outside the grant (rule 2).
   - **OpenAI workers** (latest Terra/Sol, e.g. `openai/gpt-6.1-terra`, `openai/gpt-6.2-sol`, and Luna in OpenCode) are trusted
     more on the laptop (user decision, 20/11/2026). Inside the project repo
     they may read, grep, glob and ls freely, except `.env*`, `*.pem` and
     `*.key`; they write only in the folders named in the prompt; shell only
     for checks (`bun run check`, `bun run test`, `go build`, `go vet`).
     Never: git, task, docker, ssh, network, DB-backed tests, anything outside
     the repo, their own config. State this grant in the prompt.
   - Rules 3 (never auto-granted) and 4 (audit, stop on a step outside the
     grant) apply to both.
2. **Grants to Command Code workers.** The orchestrator may grant a worker access to
   specific files/directories, only if:
   - the paths are exact (no `~`, no globs reaching outside the project, no
     parent dirs like `/Users/aike` or `~/git`);
   - the orchestrator has checked them first and they contain no secrets, tokens
     or `.env`, and no private information unless the user granted private work
     to that worker for this task (rule 9);
   - the grant is written into the task prompt as an explicit allowlist
     (`You may read/write ONLY: <paths>. Do not access anything else.`) and
     stated read-only vs read-write;
   - the orchestrator tells the user which paths were granted, in the same message
     that reports the dispatch.

    The full grant policy (scope, escalation when a grant is missing) lives in
    the **Sandbox Session** skill; this skill applies it to workers through
    task-prompt allowlists.

3. **Never auto-granted.** Secret and credential paths need an explicit user
   approval naming the path, every time — the orchestrator may not grant them on its own.
   Canonical list and rules: **Sandbox Session** → Grants → Secret paths (it
   includes `~/.config/opencode`: workers must not edit their own rules).
   Same for network/credential actions: `ssh`, `scp`, `git push`, `curl`
   uploads, package publishing.
4. **Watch for workarounds.** Verify from the diff, never from the worker's
   summary or chat. Command Code workers also get the grant audit by default
   (runbook step 3: a compact tool-call filter, not a transcript read);
   OpenAI workers only on a full audit. Any attempt to step outside the grant —
   `cat`/`find` via shell, `../` paths, symlinks, reading env vars, encoding
   tricks, editing its own config/permissions — means: stop that worker,
   show the user the evidence verbatim, and do not re-dispatch to it.
5. **Step gate.** One `hc` action per user confirmation. Only batch when the
   user says an explicit blanket go-ahead for that batch.
6. **Dialog gate.** If an agent shows trust, permission, model-switch, or
   usage/credit dialogs: stop, describe it verbatim, wait for the user to
   decide. Never press `t`, never upgrade plans, never switch models.
7. **No blind re-sends.** A timeout or stalled response does not mean the
   prompt was never delivered. Read the pane before ever resubmitting.
8. **Layout gate.** Starting, killing or removing terminals (`hc run`, `hc kill`,
   `hc rm`) requires approval. Leave every worker running unless the user asks
   for cleanup.
9. **Private content routing.** Private = WIP or proprietary code, private repos,
   customer data, unreleased features, personal or business context, private
   notes: anything the user wouldn't post publicly.
   - It may go to the orchestrator, to OpenAI workers (`openai/` in OpenCode)
     and to voxel/local.
   - Command Code ZDR workers (`commandcode/…`) get private content only when
     the user grants it explicitly for that task, naming the task (and the
     paths, rule 2). Never by default, never on the orchestrator's own
     initiative, never carried over to another task, and never as a fallback
     (not after a ChatGPT limit, not on allowance-out). Without that grant,
     Command Code tasks must be non-private.
   - Command Code free models (`commandcode-free/…`) and Muse "Contributor"
     models never get private content, even with a grant.
   - Secrets and credentials (rule 3) go to no cloud worker of any tier.

## Tier policy

| Task | Tier |
|---|---|
| Mechanics, code, docs, research, private included (rule 9) | **Default: the latest Terra (currently `openai/gpt-6.1-terra`), `medium` reasoning variant** (ChatGPT Plus, retention disabled), with the OpenAI grant from rule 1. |
| Harder or security-sensitive code (auth, crypto, access rules, concurrency), design-heavy work | **The latest Sol (currently `openai/gpt-6.2-sol`), `medium`**. The orchestrator picks Terra or Sol per task by fit, without asking, and says which in the dispatch report. |
| Picking the model | "Latest" = highest version in `opencode models \| grep openai/` (ignore `-fast` variants unless the user asks); recheck at the start of a session and update the "currently" names here when a newer one appears. The `model` in `~/.config/opencode/opencode.jsonc` is the user's own default and may be another model (even a free, non-ZDR one): a new worker opens on it, so always switch it to the chosen Terra/Sol + `medium` and check the status line before the first dispatch. On a ChatGPT usage-limit screen: stop, report the reset time (Atlantic/Canary) and ask before moving the task to Command Code. |
| Command Code, when the user asks for it or approves it after a ChatGPT limit (non-private tasks only, unless the user grants private work for that task: rule 9) | `commandcode/deepseek/deepseek-v4.1-flash`; on weekdays 01–04 and 06–10 UTC (DeepSeek peak price) start with `commandcode/xiaomi/mimo-v2.6-flash` instead. Every request carries `x-cmd-zdr: 1`. Workers get the Command Code grant from rule 1. |
| Harder task on Command Code, or the cheap model fell short on it | `commandcode/xiaomi/mimo-v2.6-pro` → `commandcode/tencent/hy4-preview` → `commandcode/deepseek/deepseek-v4-pro`; tell the user which one |
| Hard task the user asked to give to the strongest worker | `commandcode/moonshotai/Kimi-K3.1-Pro`, one task per session (its cached tokens cost ~70x DeepSeek Flash's) |
| Worker runs out of one **model's** monthly allowance (a limit error that names the model or its allowance, not the plan) | Pre-authorized by the user, no need to ask: the orchestrator switches that worker to the next `commandcode/` model with allowance left, in this order: `deepseek/deepseek-v4.1-flash` → `xiaomi/mimo-v2.6-flash` → `z-ai/glm-5.3-flash` → `minimax/minimax-m3.1-flash` → `tencent/hy4-flash` → `MiniMaxAI/MiniMax-M3` (`/models` in the pane; opencode v2.3+ has no `-m` flag), re-dispatches the task and tells the user which model it moved to and why. |
| Command Code **plan** window hit: `429 RATE_LIMITED`, "You've reached your 5-hour/weekly usage limit for your plan … resets at <time>" | The whole plan is paused and every `commandcode/` model will fail the same way, so don't switch models. Stop dispatching to Command Code workers, report the reset time (convert to Atlantic/Canary) and keep the work with the orchestrator. No voxel/local or other provider unless the user asks for it. |
| Command Code **free** models (`commandcode-free/…`: Glyph Cluster, Flint, Inkling 2 Small) | Not zero-retention: prompts may be retained or used for training. Never a default, never a fallback (not for allowance-out, not when the plan window is hit). Only when the user explicitly allows them in this session or for this launch, and only for non-sensitive content (public code, generic questions, docs with no private data). Say in the dispatch report that a free model was used. |
| Always, with Command Code | Never buy credits, turn on auto reload or remove the ZDR header. Never use Muse "Contributor" models (e.g. Muse Spark 1.3 Contributor): they train on request data. A `422 cmd_zdr_no_providers` means that model has no ZDR route: pick another, don't work around it. Any other model switch still follows the Dialog gate. |
| Privacy-critical, no external egress | voxel/local (whatever model `ia` is serving on voxel, over the VPN) — only if it answers (`ia` shows it); verify before use |
| ChatGPT Plus: every `openai/` model in OpenCode (Terra, Sol, Luna, Astra) | Retention is disabled on the user's ChatGPT Plus subscription, so it covers all of them (confirmed by the user, 03/12/2026). Latest Terra or Sol at `medium` are the workers, with the OpenAI grant from rule 1; use another reasoning variant, Luna or Astra only when the user asks; stop on usage-limit screens |
| `zai-org/GLM-5.3` and other `commandcode/` models not ranked above | Only when the user asks for them |
| Claude, and any terminal the user is driving (including the orchestrator's own, `$HC_TERMINAL_ID`) | Never dispatch from this skill. Those terminals belong to the user |

## Runbook

### 0. Preflight
`test -n "${HC_TERMINAL_ID:-}"`: if it fails, say you are not inside a
herdr-core terminal and stop (the herdr TUI was removed on 18/12/2026).
Then: `hc server status`, `hc ls --table`. Reuse existing idle OpenCode
workers instead of creating new ones. Skip your own terminal
(`$HC_TERMINAL_ID`): that is you, not a worker. Never send to a terminal whose
agent the user started by hand unless they name it as a worker.

### 1. Acquiring a worker (needs approval)
```
hc run --bg --outlive-parent --name <kebab-name> --cwd <repo-abs> opencode
hc wait <kebab-name> --timeout 45
```
`--outlive-parent` keeps the worker when the orchestrator ends (rule 8); it stays
your child, so `hc wait --children` still works. If startup times out: read it
once (`hc read <name> --lines 0`), and if it is not a dialog (rule 6) wait 15s
and check again. Never start a second copy: two failures → report and stop.

Notes (opencode v2.3.0):
- `opencode` lives in `~/.opencode/bin`; herdr-core starts programs with the
  login environment, where it is already on PATH.
- There is no `-m` flag: start plain (opens on the config default), then pick the
  model: `hc send <name> "/models"`, `hc send <name> "<model>"` (e.g.
  `gpt-6.1-terra` or `gpt-6.2-sol`; `send` pastes and presses enter), then the
  reasoning variant: `medium` for Terra/Sol (`Default` for Command Code models),
  using `hc keys <name> down enter` if a list is shown. Check the status line
  (`hc read <name> --lines 0`) shows model and variant before dispatching.
- For read-only work (reviews, research) switch to the **Plan** agent
  (`hc keys <name> shift+tab`): it cannot edit files. Plan keeps
  its own model setting, so pick the model again after switching.
- `hc send` refuses while a worker is `blocked` (a dialog): never add `--force`
  (rule 6).
- Worker tool calls are in `~/.local/share/opencode/opencode.db`
  (table `session_part`, `type='tool'`, one row per call; tool in `data` →
  `name`, arguments in `state.input`, output in `state.content`;
  `session_message.content` is empty on opencode 2.4). Session ID: the newest
  top-level session in the worker's folder (check its title matches the task):
  `sqlite3 -readonly ~/.local/share/opencode/opencode.db "select id, title from
  session_v2 where directory='<repo-abs>' and parent_id is null order by
  time_updated desc limit 1"`. Never select `data` whole: outputs and
  reasoning make it ~8x larger than the inputs. Grant audit, one line per
  call (tool + path/command/url/pattern):
  ```
  sqlite3 -readonly -separator ' ' ~/.local/share/opencode/opencode.db "
    select json_extract(data,'$.name'), replace(substr(coalesce(
      json_extract(data,'$.state.input.path'), json_extract(data,'$.state.input.command'),
      json_extract(data,'$.state.input.url'), json_extract(data,'$.state.input.code'),
      json_extract(data,'$.state.input.prompt'), json_extract(data,'$.state.input.id'),
      substr(json_extract(data,'$.state.input.patchText'),17),
      json_extract(data,'$.state.input.pattern'), ''),1,160), char(10), ' ')
    from session_part where session_id='<ses_…>' and type='tool'
    order by time_created" \
  | grep -vE '^(read|grep|glob|edit|write|patch) (\*\*\* [A-Za-z]+ File: )?(<repo-abs>/)?(<granted-path-regex>)'
  ```
  Empty output = every file call stayed inside the grant. Whatever remains
  (shell, webfetch, execute, subagent, or a path outside the grant) is checked
  against rule 1. A `patch` line shows only its first file: the diff check
  (step 3) covers writes to the rest.

### 2. Dispatch
**One task, one OpenCode session.** Context is re-sent on every step and is what
burns the Command Code plan (one long session re-sent 200-400K tokens per step
and used the weekly window in a day). Before each new task on an existing
worker: `hc send <name> "/new"`, then check the status line still shows the intended model (pick it
again with `/models`, variant included, if not). Only follow-ups to the same task stay in the
same session.
```
hc send --if idle --wait --timeout 120 <name> "[herdr-fleet task] <single, concrete task + path allowlist>"
```
Every prompt starts with `[herdr-fleet task]`: it is how a worker that also
has this skill knows it is a worker and not the orchestrator.
`--timeout` (seconds) goes with `--wait`. For long tasks, send without
`--wait` and keep working; `hc wait --children any` returns on the next
worker's news (turn ended, blocked, error, exit), or `hc wait <name>` for one.
A wait that times out leaves the turn running: read before resending (rule 7).
Every prompt that involves files must end with the allowlist (see the
**Grants** section of the **Sandbox Session** skill).
No allowlist → the worker gets a pure text task (no file access).
Every prompt also asks the worker to end with a report of at most 15 lines:
files changed, checks run and their result, anything left open. Verification
reads only that report, not the chat.

### 3. Collect + verify (evidence, not vibes)
The diff is the evidence; the chat is not. Keep the orchestrator's reading to
what the change itself needs, so the tokens are spent by the workers.
```
hc wait <name> --timeout 60
hc read <name> --lines 30
```
While a worker is `working`, `blocked` or `error`, `read` returns only the screen,
marked incomplete: wait and retry once, then use what the screen shows.
Default verification, every worker:
1. **Tier:** the status line shows the expected model (the chosen Terra/Sol with
   `medium`, or the model it was switched to).
2. **Report:** read only the worker's final report (the last ~30 lines).
3. **Diff:** `git diff --stat` (plus `git status --short` for new files), then
   read the diff itself, deeper for riskier code. It must match the report and
   the task, and touch only the granted write paths; worker summaries have
   claimed work that was never done.
4. **Checks:** re-run the project's check/test command that the grant allows
   (`bun run check`, `bun run test`, `go build`, `go vet`) yourself rather than
   trusting the reported result; on success report it in one line.
5. **Grant audit:** Command Code workers always (the filter in step 1 notes:
   empty output means clean). OpenAI workers only on a full audit.

**Full audit** (transcript and every tool call) only when: the user asks for it
("audit", "check the chat") for that task; the grant audit shows anything
outside the grant; the diff contradicts the report; or a check fails in a way the
diff does not explain. Then read the worker (`hc read <name> --lines 120` or more) and the
tool-call inputs, never whole `data` rows.

Report what you verified (diff, checks, audit or "no audit"), quoting the
worker's report where it matters.

### 4. Escalate & stop
On `blocked`, `error`, no status, repeated timeouts, or cryptic output: capture
`hc get <name>` + `hc read <name> --lines 20`, show them, stop.
