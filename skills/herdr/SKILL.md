---
name: herdr
description: This skill should be used when the user runs /heavy:herdr, wants to see heavy runs in the herdr sidebar, asks why the heavy tokens do not show in herdr, or sets up heavy together with herdr, even without naming the skill. It links the herdr plugin local.heavy-queue that heavy generates, adds rows for the heavy tokens to the agent rows of the herdr config, and binds keys for the queue.
license: MIT
compatibility: Claude Code with the heavy plugin and herdr 0.9.1 or newer
---

# Show the heavy queue in herdr

heavy writes the herdr plugin `local.heavy-queue` at every session start to `${CLAUDE_PLUGIN_DATA}/herdr/heavy-queue`. It reports each run of an agent's pane as a token: `heavy`, `heavy_2`, `heavy_3`, the third with `+<n> more` from four runs on. herdr shows a token only where a sidebar row names it, so the setup links the plugin, adds the rows and binds the keys.

## 1. Check herdr

Run `herdr --version`. Without herdr 0.9.1 or newer, stop and say so; heavy works without herdr.

## 2. Link the plugin

The folder is `${CLAUDE_PLUGIN_DATA}/herdr/heavy-queue`, or `ls -d ~/.claude/plugins/data/heavy*/herdr/heavy-queue` when that text stayed unreplaced. It must hold `herdr-plugin.toml`; if not, the session start's stderr note says why. Resolve it with `cd … && pwd -P`, since herdr stores resolved paths.

Compare it with `.result.plugins[0].plugin_root` of `herdr plugin list --plugin local.heavy-queue --json`:

- none listed: `herdr plugin link "<folder>" --enabled`, with the options after the path;
- the same folder: nothing to do;
- a folder inside a heavy plugin root or the plugin cache, which an old heavy linked: `herdr plugin unlink local.heavy-queue`, then link;
- any other folder may be the user's own copy: name it and ask whether heavy may replace it.

The link never has to move: every newer heavy rewrites the manifest in this folder, and an older one never overwrites a newer manifest. Do not run this skill for an update.

## 3. Add the rows

```toml
[{ token = "$heavy", rules = [{ starts_with = "▶", fg = "#fabd2f", bold = true }, { starts_with = "⏸", fg = "#fe8019" }, { starts_with = "⧗", fg = "#928374" }, { starts_with = "✓", fg = "#b8bb26" }, { starts_with = "✗", fg = "#fb4934", bold = true }] }],
[{ token = "$heavy_2", rules = [{ starts_with = "▶", fg = "#fabd2f", bold = true }, { starts_with = "⏸", fg = "#fe8019" }, { starts_with = "⧗", fg = "#928374" }, { starts_with = "✓", fg = "#b8bb26" }, { starts_with = "✗", fg = "#fb4934", bold = true }] }],
[{ token = "$heavy_3", rules = [{ starts_with = "▶", fg = "#fabd2f", bold = true }, { starts_with = "⏸", fg = "#fe8019" }, { starts_with = "⧗", fg = "#928374" }, { starts_with = "✓", fg = "#b8bb26" }, { starts_with = "✗", fg = "#fb4934", bold = true }] }],
```

Each row colours its token by the leading symbol: yellow while the run runs, orange while paused, grey while waiting, green or red for 30 seconds after the end.

The rows go into every agent row list of `~/.config/herdr/config.toml`; for a symlink, edit its target and name it. That is `rows` under `[ui.sidebar.agents]` and each list under `[ui.sidebar.agents.rows_by_agent]`, since an agent with its own list ignores `rows`. Replace a row that holds `$heavy` already; otherwise add the three as the last rows, or before a closing separator row such as `[{ token = "$sep" }]`. Without any `rows`, write herdr's default `[["state_icon", "machine", "workspace", "tab"], ["agent"]]` plus the three. A list takes at most 16 rows; when the three do not fit, ask which rows to drop.

## 4. Bind the keys

```toml
[[keys.command]]
key = "prefix+f"
type = "plugin_action"
command = "local.heavy-queue.forward"
description = "heavy: move the queued run of this pane one place ahead"

[[keys.command]]
key = "prefix+d"
type = "plugin_action"
command = "local.heavy-queue.dashboard"
description = "heavy: open the dashboard next to this pane"
```

Skip a block whose `command` is bound already, and pick a free key when `prefix+f` or `prefix+d` is taken.

The config is the user's. Before writing rows and keys, ask one yes/no question in everyday words and in the user's language, such as "I'll add three rows for the heavy runs and the keys prefix+f and prefix+d to your herdr config. OK?" Show the diff only on request. After the yes, run `herdr config check`, and `herdr server reload-config` only when it reports no errors.

## 5. Check

The check must not hold up the runs of other sessions.

1. Run `herdr plugin action invoke refresh --plugin local.heavy-queue`, then `heavy --status --json`.
2. When a run waits or runs, find its agent in `herdr agent list` with a `tokens.heavy` such as `▶ 6m · ci`. Report that line and stop.
3. Only when the queue is empty, run `heavy sleep 20` with `run_in_background`. This pane's agent (`$HERDR_PANE_ID`) shows `▶ <1m · sleep`, and after the 20 seconds `✓ <1m · sleep` for 30 seconds. If another run starts to wait behind it, stop it with `TaskStop`. Report both observations.
