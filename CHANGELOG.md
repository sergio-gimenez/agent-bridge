# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.3.0] - 2026-12-13

### Added

- **Antigravity limits.** `AG` gets 5h and 7d bars and can be the suggested
  target. They come from `agy usage --json` and cover the model group of the
  model set in `agy`'s settings; `agy` keeps a separate group for Claude and
  GPT models.
- **Limit resets.** `agb limits`, the account chooser and the picker's limits
  line show when a Codex or Antigravity account has resets to redeem and when
  the first one expires, as `1 reset available, expires in 12d`. `agb limits`
  also names each one, such as Codex's `Full reset (Weekly + 5 hr)`.
  `agb limits --json` reports them as `resetCredits` and `resets`. agb
  doesn't redeem them; the tool does. Claude Code accounts never show one,
  because Anthropic returns that count only to Claude Code.

### Fixed

- **Herdr restores conversations started from the picker.** Reading Codex
  limits made Herdr label the picker's pane as Codex. A Claude conversation
  launched from it then lost its session ID, so a Herdr restart left that pane
  as a plain shell. The limits check no longer joins the pane's foreground
  process group, and the resume hook reports a dropped session ID again on the
  next prompt. Conversations already running recover on their next prompt
  once agb is updated.
- **Herdr restores Antigravity conversations.** `agb herdr install` only set
  up Claude and Codex, so Herdr never learned an `agy` pane's conversation ID
  and a restart left it as a plain shell. It now also installs Herdr's own
  `antigravity-cli` integration when `agy` has run on the machine; `--target
  ag` installs only that. Run `agb herdr install` again, then restart any open
  `agy`. Restored `agy` conversations start without YOLO.

## [2.2.0] - 2026-11-26

### Added

- **Antigravity CLI.** Conversations from Google's `agy` show up in the list as
  `AG`, searchable by your prompts and titled from its own summaries. `Enter`
  resumes one with `agy --conversation`. `Ctrl+T`, `Tab` and `Ctrl+N` can send
  a conversation from any other tool into Antigravity, to use its Gemini 4
  models, and back out again. `agy` has no fork flag, so `Ctrl+F` starts a new
  conversation seeded with the transcript. The `AG` target appears once `agy`
  has run on the machine; `"antigravity": false` in the config hides it, and
  `"antigravity": { "skipPermissions": true }` sets its default. Its limits show
  as `unknown`, because `agy` reports usage only inside its own TUI.
  `agb sync` refuses `ag` as a profile target until it can write `agy`'s MCP
  config. See [Antigravity](docs/agents/antigravity.md).

### Changed

- **Documentation reorganised.** The site has its own landing page, an install
  guide covering every agent, a page per agent under
  [docs/agents/](docs/agents/index.md) with a table of what works where, and an
  Extend section with [scripting agb](docs/extend/scripting.md) and
  [adding an agent](docs/extend/adding-an-agent.md). The multiple-account guides
  moved to `docs/agents/claude-code.md` and `docs/agents/codex.md`.

## [2.1.0] - 2026-11-03

### Added

- **Secret conversations.** `Ctrl+S` in the new conversation dialog, or
  `agb new --secret [--model ID]`, starts an OpenCode session whose store lives
  in RAM, without plugins or MCPs, and is deleted when OpenCode exits. Only
  models that keep nothing can be picked: local endpoints, and OpenCode Go
  models listed with zero retention in its privacy table. The rest are shown
  with the reason they are left out, and `secret.models` in the config
  overrides the decision. See [secret conversations](docs/secret.md).

### Fixed

- The new conversation, secret and "Open in…" dialogs show a permission bypass
  with the list's red `YOLO` badge, instead of dim text that was easy to miss.

## [2.0.0] - 2026-10-28

### Changed

- **A new README and demo.** The README leads with the logo, a feature
  overview and a diagram of where sessions go; the long reference sections
  moved to [forks and handoffs](docs/forking.md),
  [memory and diagrams across tools](docs/integrations.md) and
  [configuration and internals](docs/reference.md). The demo fixture now has
  invented subscription limits, and every recording was redone against it.
- The project is now **AgentBridge**, with `agb` as its CLI. The local installer
  removes obsolete command aliases. Configuration, cache paths, and environment
  overrides use `~/.config/agentbridge`, `~/.cache/agentbridge`, and `AGB_*`.
  Legacy configuration remains readable during migration.
- Cross-tool and cross-account handoffs preserve text formatting, carry the
  opening request and latest readable saved compaction summary, and retain
  recent turns within a 60,000-byte prompt budget. Untruncated conversation
  snapshots in `~/.cache/agentbridge/handoffs/` let the receiving agent recover omitted
  requirements and decisions. OpenCode's complete raw export is saved too.
- **A cleaner picker.** One line per session (source, title, project, age like
  `12m` or `3d`) instead of four, so about three times as many fit on screen,
  and the list scrolls with the selection instead of paging. The selected
  session sits in a rounded card with its prompts and replies wrapped in
  conversation order. One footer line says what each key will do. A pinned
  target shows as an arrow in the target tool's colour instead of a
  `[CC1→CX2]` badge on every row. Wide characters such as emoji and CJK no
  longer throw the columns out of line.
- `Ctrl+←` / `Ctrl+→` resize the list against the card, and the split is
  remembered in `~/.cache/agentbridge/layout.json`.
- A split escape sequence (an arrow key arriving in two reads over a slow SSH
  link) no longer cancels the picker as if Escape had been pressed.
- **Rewritten in Go.** `agb` is now a single static binary with no Node
  runtime, and the picker is up in a few tens of milliseconds instead of
  seconds. Output, keys, flags and config are unchanged.
- A session cache at `~/.cache/agentbridge/index.gob` (`AGB_CACHE_PATH` to move it)
  means a launch only reads transcripts that changed since the last one, and
  for a transcript that grew, only its new lines. OpenCode prompts are
  re-queried only for sessions whose `time_updated` moved. `--rescan` rebuilds
  the cache.
- Opening a session replaces the `agb` process with the tool instead of
  running it as a child.
- The picker draws on the terminal's alternate screen, so your scrollback is
  left as it was, and redraws in place instead of clearing on every keystroke.
- Building and development go through `make` (`make install`, `make test`,
  `make demo`, `make demo-record`) in place of the npm scripts. Demo sessions
  now live in `demo/data.json`.

### Added

- **Releases.** Tagging `vX.Y.Z` builds static Linux and macOS binaries (amd64
  and arm64) with GoReleaser and publishes them with this changelog's section as
  the notes. `curl -fsSL https://agentbridge.sergiogimenez.com/install.sh | sh`
  installs the latest one into `~/.local/bin` after checking its checksum, and
  `agb version` prints what is installed.
- **A fuller new conversation dialog.** `Ctrl+N` suggests the directories you
  have sessions in, newest first (`↑`/`↓` or a click); typing filters them, and
  a typed path lists the subdirectories it completes to. Every account shows a
  bar per limit window, when the tightest window resets, and which one is
  suggested. `←`/`→`, `Tab` or a click pick an account; `Ctrl+G` picks the
  suggested one.
- **`Ctrl+T` opens the same account list for the selection.** Instead of
  cycling blind, it shows every account with its limit bars; `Enter` resumes
  the conversation in the chosen one and `Ctrl+F` forks it there. `Shift+Tab`
  still cycles the pinned target backwards.
- **A built-in guide.** `F1` in the picker or any of its dialogs (or `?` with an
  empty search) opens a scrollable guide to routing, forks, accounts, limits,
  permissions, transfers and shared setup; `agb help` prints it in the shell.
- **Several OpenCode stores.** `opencodeAccounts` entries (`name`, `command`,
  `dbPath`, optional `configHome`) add OpenCode wrappers with their own session
  database as extra targets beside `oc`. Resuming stays in the session's store
  and wrapper; crossing stores is a seeded fork. Each store is cached separately.
- Subscription-aware target suggestions. The picker asynchronously compares
  rolling Claude Code and Codex limits across configured accounts, marks blocked
  subscriptions, and suggests the account with the greatest headroom in its
  most constrained window without changing native resume behavior. `Ctrl+G`
  pins that suggestion. `agb limits --json` provides the
  provider-neutral integration contract; a private two-minute cache keeps
  launchers fast and preserves the last observation while offline.

- `docs/multiple-claude-accounts.md` walks through adding another account
  end to end: wrapper and login, `claudeAccounts`, setup profile targets and
  `memory.share`, `agb plan`/`agb sync`, and per-account integrations.
- **Shared Claude Code memory across accounts.** A setup profile's
  `"memory": {"share": ["cc1", "cc2"]}` keeps the first account's per-project
  memory folders as the store and links every other account's to them, merging
  what each already has first (new files move, `MEMORY.md` indexes are joined,
  a file that differs is a conflict). `agb plan` shows a `memory` step per
  project; nothing is deleted, the replaced folders go to the sync backups.
- **`agb open SESSION-ID`** does what `Enter` does in the picker, without the
  picker, so a launcher button or script can resume a session it found with
  `agb --print --json`. It takes the id or a unique prefix, `--target` to route
  it elsewhere, `--fork`, and `--dangerous`/`--safe`.
- Mouse controls for selecting conversations, scrolling the list and using
  visible footer actions. Right-click or `Ctrl+E` opens a conversation action menu.
- `Ctrl+N` and `agb new` start blank conversations with an agent/account and
  project directory chooser.
- Automatic right-click forwarding for the agb picker inside Herdr panes.
- A recorded GIF of conversation actions and new conversations, plus a Herdr
  guide covering local use and transfers to remote panes.
- **Push and pull sessions between your machines.** `Ctrl+O` in the picker opens
  a push panel in place of the card: it finds the project on the other machine,
  shows each check as it passes, says what will be sent, and pushes on `Enter`.
  `←`/`→` pick the machine, `Ctrl+D` the directory there, and `Ctrl+K` ends the
  session here first when it is still open. `Ctrl+R` browses another machine's
  sessions (`laptop ▸ desk` in the header); `Enter` pulls one and resumes it
  here. `agb push HOST ID` and `agb pull HOST ID` do the same from the command
  line. The session resumes as the same session on the other side. Nothing is
  synced: the copy being sent replaces the other one. Both stop when the session
  is open on either side, or when the receiving side's copy is bigger, since
  that one went on without this one. Git state is a note, never a stop. See
  [docs/push-pull.md](docs/push-pull.md).
- When the project directory is missing on the receiving machine, push and
  pull suggest cloning it and offer to copy it over with `rsync -a --mkpath`:
  the command asks right after the checks, and the picker asks in a box with
  **Copy & push** / **Copy & pull** and **Not now** buttons (`Enter`/`y`,
  `n`, or a click). Without a terminal, or on a dry run, they print the
  command instead.
- `arrive` in the config: per host, a shell command run there once a pushed
  session has landed, such as opening it in a herdr tab.
- `agb --print --json` lists sessions as JSON, with whether each is open; it is
  what `Ctrl+R` runs on the other machine.
- `make demo` reaches a fake second machine, "desk", and `make demo-record
  DEMO=push` / `DEMO=pull` record the push and pull demos.

- Shared setup profiles for local skill folders and stdio/HTTP MCP definitions
  across OpenCode, Claude Code, and Codex accounts. `agb setup --example` prints
  a starter configuration, `agb plan` previews changes, and `agb sync` applies
  them with ownership tracking, conflict/drift detection, and private backups.
  `--check`, `--dry-run`, and `--json` support automation and agent-driven setup.
- **Codex as a third tool.** `agb` reads Codex rollouts from
  `~/.codex/sessions/**/rollout-*.jsonl`, lists them alongside OpenCode and
  Claude sessions under `[CX*]` badges, resumes them with `codex resume <id>`
  and forks them natively with `codex fork <id>`.
- Multiple Codex accounts, mirroring the Claude ones: `codexAccounts` and
  `defaultCodexAccount` in `~/.config/agentbridge/config.json`, each account naming its
  own isolated `CODEX_HOME`.
- `--target NAME` selects the initial target by account name, or `oc` for
  OpenCode. `--codex-account` joins `--claude-account` as the long way to say
  the same thing.
- `CODEX_HOME` and `CODEX_SESSIONS_PATH` override where Codex sessions are read
  from, the way `CLAUDE_PROJECTS_PATH` already did for Claude.
- `AGB_DRY_RUN=1` prints the command `agb` would run (target tool, account,
  working directory) instead of launching it.
- A synthetic demo fixture (`npm run demo`) that builds a complete fake home of
  OpenCode, Claude and Codex sessions, so the picker can be tried, developed
  against and recorded without touching real session history. The fixture now
  creates the project directories too, so opening a demo session no longer trips
  the "session directory no longer exists" guard.
- Scripted asciinema recording of the demo (`npm run demo:record`,
  `npm run demo:gif`) behind the README's animation.
- CI running typecheck, tests and build on Node 20, 22 and 24.
- `CONTRIBUTING.md`, issue templates and a pull request template.
- `npm run install:local` suggests the plugins that share Claude Code memory
  with OpenCode and Codex, for tools that are installed and don't have one set
  up yet.
- `npm run install:local` also suggests `claude-mermaid`, the MCP server that
  renders Mermaid diagrams, for whichever of the three tools don't have it
  configured yet.
- `Ctrl+Y` in the picker toggles yolo (permission checks bypassed) for the
  launch about to be made; a red `YOLO` on the status line says it is on.
- `skipPermissions` can be set per agent: on any entry of `claudeAccounts` or
  `codexAccounts`, or under `"opencode"`. It follows the target, and sits
  between the `--yolo`/`--safe` flags and the global default.

### Changed

- `Ctrl+T` now cycles **every** destination (OpenCode, each Claude account,
  each Codex account) rather than only the Claude accounts, and `Shift+Tab`
  cycles the same list backwards. With three tools there is no single "other"
  one, so `Tab` now opens in the *next tool*, skipping the other accounts of
  the current one.
- Until the target is cycled it follows the selection, so `Enter` resumes what
  you picked in the account it already lives in. Previously the target started
  pinned to the default Claude account, which showed a `[CC2→CC1]` route on a
  session you had only just selected.

### Fixed

- The new-conversation dialog shows its starting directory as `~/…`, the way
  its suggestions already do, instead of the absolute path.
- **Herdr restores the original Claude or Codex account.** `agb herdr install`
  installs native integrations and account-aware resume hooks for configured
  accounts. Hooks track the current session after a fork, `/clear` or `/resume`
  and keep agb's permission choice when Herdr restarts. Installation backs up
  settings, preserves unrelated hooks and supports previews and removal. See
  [the Herdr guide](docs/herdr.md#restore-conversations-after-a-restart) for setup
  and recovering conversations opened before installation.

- **OpenCode 2 sessions show up again.** OpenCode 2 keeps sessions in
  `session_v2` and `session_message`; AgentBridge read only the old tables, so
  it missed every session since the upgrade, and a store without the old
  tables (a fresh OpenCode 2 install) listed none. Both stores are read now,
  the newer row winning for a migrated session. One untitled session (its
  first turn failed) no longer hides every OpenCode session.
- **Opening into OpenCode 2 follows its CLI.** A new seeded session opens the
  TUI with `--prompt` (OpenCode 2's `run` is headless and has no `--dir`), a
  fork takes the seeded route because the TUI has no `--fork`, and the
  transcript comes from `opencode session export`, read from a file because
  OpenCode 2 cuts a piped export off at 256 KiB.
- `agb --print --json` lists OpenCode sessions too, so a local launcher can
  offer them; `agb pull` still leaves them out, since a database row cannot
  travel. `opencode --session <id>` counts as the session being open.
- **Codex tables no longer end up inside an AgentBridge MCP block.** Codex adds
  new tables (project trust, hook trust) after the last table but before
  trailing comments, so a block at the end of `config.toml` swallowed them and
  the next sync of that entry failed. Owned blocks are now written above the
  first table AgentBridge does not own, a rewrite moves anything foreign out of
  its markers, and `agb plan` shows a `repair` step for a file already in that
  state.
- Rows no longer advertise a route they are not going to take. While the target
  follows the selection, an unselected row used to render as `[OC→CX1]` because
  the target happened to sit on the highlighted Codex session; every badge now
  stays native until a target is pinned.
- A `CLAUDE_CONFIG_DIR` inherited from the surrounding shell is no longer
  printed by `AGB_DRY_RUN` as though `agb` had chosen it.
- `agb --print | head` no longer dies with an unhandled `EPIPE` stack trace when
  the reader closes the pipe early.
- `--print` now abbreviates the home directory to `~` the way the picker
  already did, so listings are consistent and safer to paste into an issue.

## [1.0.0]

### Added

- Multiple Claude Code accounts: `ocs` scans each configured account's projects
  directory, preserves account ownership when resuming, and shows the target
  account route in the badge (`[CC1]`, `[CC1→CC2]`).
- `Ctrl+T` cycles the target Claude account; `Shift+Tab` opens into it.
- `Enter` follows the displayed route rather than always resuming natively.
- Cross-tool open (`Tab`): because session ids are not portable between
  OpenCode and Claude Code, this forks a new session in the target tool seeded
  with the full transcript of the picked one.
- Permission bypass with `--dangerous` / `--skip-permissions` / `--yolo`, a
  `--safe` override, and a `skipPermissions` default in
  `~/.config/ocs/config.json`.
- Search across titles, directories and all user prompts, with `--assistant` to
  include assistant text.
- Responsive two-column picker that adapts to the terminal size, with match
  highlighting and paging.
- `--print` to list recent sessions without opening the picker.
- `npm run install:local` to install `ocs` into `~/.local/bin` without root.

[Unreleased]: https://github.com/sergio-gimenez/agent-bridge/compare/v2.3.0...HEAD
[2.3.0]: https://github.com/sergio-gimenez/agent-bridge/releases/tag/v2.3.0
[2.2.0]: https://github.com/sergio-gimenez/agent-bridge/releases/tag/v2.2.0
[2.1.0]: https://github.com/sergio-gimenez/agent-bridge/releases/tag/v2.1.0
[2.0.0]: https://github.com/sergio-gimenez/agent-bridge/releases/tag/v2.0.0
