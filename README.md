# snippets-view

[中文](README_zh.md)

A terminal snippet manager. It keeps text snippets and their groups in `~/.config/snippets-view/` and types the chosen snippet into a terminal pane. It runs in Otty's details panel, as a Herdr plugin pane, or as a pane in Rex or Tern. The binary is `~/.local/bin/snippets-view`. It was called `otty-snippets-view` before, and so was the repository; GitHub forwards the old address.

## Install

One line installs the latest release and registers it as the details-panel view. Running the same line again updates to the newest release:

```sh
curl -fsSL https://raw.githubusercontent.com/elonnzhang/snippets-view/main/install.sh | sh
```

The script puts the binary in `~/.local/bin/snippets-view`. When Otty is installed it also writes `details-view` into `~/.config/otty/config.toml` (keeping an existing `--lang`), reloads the config and stops any running copy, so the next ⌘⇧R opens the new build; without Otty it installs the binary only. It keeps the previous binary as `~/.config/snippets-view/snippets-view.bak`, records the installed tag in `~/.config/snippets-view/.version`, and skips the work when that tag is already the latest. It never turns on `ipc-allow-send-keys` — it only reminds you when that switch is off. `details-view` is a list, one view per line; the script rewrites only the snippets entry (or adds it at the end) and writes the other views back as they were.

| Option | Meaning |
| --- | --- |
| `--check` | print installed and latest tags, then stop |
| `--dir <path>` | where the binary goes (default `~/.local/bin`) |
| `--version <tag>` | a specific release instead of the latest |
| `--from <binary>` | install a local build instead of downloading; `--from dev` builds the checkout |
| `--force` | reinstall the same tag (`FORCE=1 sh` before the installer when piping) |
| `--no-config` | only place the binary; leave Otty's config alone (the default without Otty) |
| `--no-restart` | leave a running view alone (it keeps the old build until reopened) |
| `--config-file <p>` | read and write this config instead of Otty's own |

Options after a pipe go through `sh -s --`, e.g. `curl -fsSL …/install.sh | sh -s -- --check`.

It reads the latest tag from the `releases/latest` redirect, so it needs neither `gh` nor a GitHub token and does not hit the API rate limit.

With Go installed, `go install` works too. It builds for this machine only (no universal binary) and does not touch Otty's config:

```sh
GOBIN=~/.local/bin go install github.com/elonnzhang/snippets-view@latest
```

`snippets-view --version` prints what it was built from. Register it in Otty with `init`:

```sh
snippets-view init            # add or update the snippets entry, then reload Otty
snippets-view init --reset    # remove it again
```

`init` points the entry at the binary it is run as and keeps that entry's other fields and `--lang`. Like the script, it changes only the snippets entry (`id="snippets"`, or a command that runs `snippets-view` or `otty-snippets-view`) in the `details-view` list; the other views stay. Then reopen the panel (⌘⇧R twice).

| Flag | Meaning |
| --- | --- |
| `--lang en\|cn` | language for the view's command (default: keep the current one, else English) |
| `--print` | print the `details-view` list it would write, one view per line, and stop |
| `--reset` | remove the snippets entry instead of writing it |
| `--config-file <p>` | edit this config instead of Otty's own (no reload) |
| `--no-reload` | don't ask a running Otty to reload its config |

From a checkout, `./release.sh` is the development loop: vet, test, then build and install the working tree (`sh install.sh --from dev`); `--fast` skips vet/test and `--zip` also builds the release zip. `sh install.sh --from dev` on its own is the same loop without the checks, and works with the panel open — the installed command changes on every run, which is what makes Otty start the new build. The Herdr plugin needs nothing extra — its `run.sh` rebuilds the binary it uses whenever a `.go` file is newer.

`details-view` must be quoted `key="value"` pairs; JSON is rejected. Otty does not restart a running view when the config is reloaded, which is why the script rewrites the command and stops the old process: with the panel open it switches to the new build, otherwise reopen the panel (⌘⇧R twice).

In Otty, sending a snippet to a pane requires `ipc-allow-send-keys = true` in the config. Without it, run/fill fails with "rejected (check ipc-allow-send-keys)".

### Moving from otty-snippets-view

Earlier versions kept the binary, `groups.json` and `trash/` in `~/.config/otty/views/otty-snippets-view/` and used Otty's `~/.config/otty/recipes` for the snippets. On its first start (and when install.sh runs), snippets-view moves `groups.json` and `trash/` to `~/.config/snippets-view/` and copies Otty's text snippets once into `~/.config/snippets-view/recipes/`. Files keep their names, so group assignments still match. Nothing that already exists in the new folder is overwritten; a trash file whose name is taken stays where it was and is reported. `snippets-view migrate` runs the same steps by hand. This happens whether or not Otty is still installed, so moving from Otty to Rex, Tern or Herdr keeps your snippets and groups: every host reads `~/.config/snippets-view`. When it also rewrote Otty's `details-view`, install.sh then moves the old folder to the Trash if only the old binary and its install record are left in it; without Otty (or with `--no-config`) the old folder stays, since Otty may still run the binary in it.

From then on the two snippet folders are separate: snippets added here no longer show up in Otty's Recipes settings or command palette, and Otty's own recipes are not read any more.

## Options

| Option | Meaning |
| --- | --- |
| `--lang en\|cn` | UI language, English by default. Also `--lang=cn`; `zh`, `zh-CN` and `中文` work as well. |
| `--version` | print the build version and exit (also works for a `go install` build). |
| `SNIPPETS_LANG` | Same as `--lang`; the flag wins. |
| `SNIPPETS_HOME` | Where `groups.json`, `trash/` and `recipes/` live, default `~/.config/snippets-view`. Setting it turns off the move from the old folder. |
| `SNIPPETS_RECIPES_DIR` | Snippet directory, default `$SNIPPETS_HOME/recipes`. `OTTY_RECIPES_DIR` is the older name and still works. Setting either turns off the copy from Otty's recipes. |

For a Chinese UI, use `command="~/.local/bin/snippets-view --lang cn"` (with the full path).

## Layout

From top to bottom:

1. Tab bar: **List** (flat, each row tagged with its group) and **Groups** (tree by group, foldable, for managing groups). Tab, `1`/`2` or a mouse click switches tabs.
2. Snippet list.
3. Detail area: name, alias, group and the full text with syntax highlighting. The language is guessed, falling back to shell. Drag the top border (`── detail ═══ ──`) with the mouse to resize it, or press `+` / `-`.
4. Key hints, in two rows: each key with its tip directly below. Status messages get the line just above the hints, so the keys always stay visible.

The selected tab and the detail height are saved in `groups.json`.

## Keys

| Key | Action |
| --- | --- |
| `⏎` / double-click | Run in the focused pane (on a group: fold) |
| `o` | Fill in without running |
| right-click | Context menu: on a snippet fill in / edit / move / delete / new; on a group new sub-group / rename / move / delete; on empty space new group / snippet |
| `y` | Copy to the clipboard |
| `a` | New snippet (in the Groups tab it goes into the current group) |
| `e` | Edit snippet; on a group, rename it |
| `m` | Move to a group (menu); on a group header, move the group under another |
| `M` | New sub-group under the selected group |
| `c` | Color of the selected snippet or group (`1`–`6` pick, `0` clears); also in the right-click menu |
| drag | Drag a snippet onto a group (Groups tab) |
| `d` / `x` / `Delete` | Delete, after a confirmation box (`y` deletes, any other key cancels); the file moves to `trash/` |
| `n` / `r` | New group / rename group |
| `[` / `]` | Reorder groups |
| `/` | Search; `Esc` clears it |
| `R` / `⌃R` | Reload from disk |
| `↑↓` `jk` `PgUp/PgDn` `g/G` `←→` | Navigate; left/right also fold and unfold |
| click empty space | clear the selection (the detail area empties) |
| click a hint | run the key it names |

From a cleared selection, `↓` selects the first row and `↑` the last one.

New and rename group, new and edit snippet, and the delete confirmation open a box in the middle of the screen; the list stays visible around it. A click outside the box cancels, except on the hint rows, which keep running their key (`⌃S` saves, `⏎` confirms, `Esc` cancels). A name that is rejected keeps the box open with the reason inside it.

Form: `Tab` / `⇧Tab` switches fields, `⌃S` saves, `Esc` cancels. Alias is required and cannot contain spaces. A long body grows the box to at most two thirds of the screen and scrolls inside it beyond that (`↑`/`↓` mark what is out of view, the wheel scrolls it), and typing keeps the caret in view. Click anywhere in a field — name, alias or the body — to put the caret on that character and keep typing there.

Placeholders in a snippet's text: `{{clipboard}}` `{{date}}` `{{time}}`. `{{cursor}}` only works in Otty's own expander and is removed here.

## Groups

- A name like `[group]-name` puts the snippet into group `group` automatically. The group is created if it doesn't exist; matching ignores case. The list shows the snippet as `name` inside its group.
- Moving a snippet by hand overrides its prefix. Moving it back to its prefix group drops the override.
- Deleting a group moves its members to Ungrouped and does not recreate the group from their prefixes.
- Renaming a group keeps its prefix-matched members.
- Ungrouped is only a display label. You can't create a group with that name in either language.

### Nested groups

- Groups form a tree. Press `M` on a group to create a sub-group under it, or `m` to move it under another group (or back to the top level). In the Groups tab you can also drag one group header onto another.
- A group can't be moved under itself or one of its own sub-groups.
- Folding a group hides its sub-groups and their snippets too.
- `[` / `]` reorder a group among its siblings only.
- Deleting a group deletes its sub-groups as well; all their snippets move to Ungrouped.

## Herdr plugin

The same binary also runs as a Herdr plugin pane, showing the snippets beside the pane you are working in. Install the plugin once (needs Go: the manifest builds the binary during install):

```sh
herdr plugin install elonnzhang/snippets-view/plugins/herdr
```

and bind a key to its action in `~/.config/herdr/config.toml`:

```toml
[[keys.command]]
key = "prefix+shift+s"
type = "plugin_action"
command = "local.otty-snippets.open"
description = "snippets"
```

`⏎` types the snippet into the pane the sidebar was opened from (Herdr's invocation context, not the sidebar itself), `o` only fills it in without pressing Enter. `SNIPPETS_TARGET_PANE` overrides the target. Snippets and groups are the same files the Otty view uses, so both hosts stay in sync.

Herdr has no widget slot in its own sidebar, so the plugin opens a split pane — the closest placement it offers. See [plugins/herdr/README.md](plugins/herdr/README.md) for details.

## Rex and Tern

In Rex or Tern the view is an ordinary pane beside the shell you work in. A plugin opens it from a key or the command palette:

```sh
snippets-view rex install     # Rex action "snippets" (palette: Snippets: Toggle View), alt+cmd+s
snippets-view tern install    # Tern command "Snippets", ctrl+alt+s
```

The key opens the view as a sidebar along the right edge of the window, 10% of its width, and focuses it. In Rex it runs the full height of the window. Tern splits panes rather than the whole layout, so its sidebar runs the full height unless the rightmost column is split top and bottom; then it sits beside the top pane of that column. Tern opens the split at half width and then shrinks it to 10% (at least 12 columns). Pressed again from another block it goes to the open view; pressed in the view it closes it. The view starts with the block you opened it from as its target.

- `rex install` writes `~/.config/rex/plugins/snippets/init.lua` (beside `$REX_CONFIG` when that is set) and a block between `-- >>> snippets-view >>>` marker lines in `init.lua` that loads it, checks the result with `rex config check`, then runs `rex config reload`. Nothing else in `init.lua` changes. `--key K` picks another key (`--key ""` binds none), `--no-reload` skips the reload. `snippets-view rex uninstall` removes the block and the file.
- `tern install` installs the package with `tern plugin install --force`, which reloads Tern's plugins. Tern leaves out a plugin key that its preset already uses; change the key in Tern's keyboard settings (the action is `plugin.snippets-view.toggle`). `snippets-view tern uninstall` removes it.
- Both point at the binary they are run as, so run them again after moving it. The plugin sources are in `plugins/`.

Without the plugins, split a pane yourself and run the binary in it:

```sh
rex split --split=right --ratio 10 -- ~/.local/bin/snippets-view
tern split @focused right -- ~/.local/bin/snippets-view
```

The view finds its terminal from the variables each one sets in its panes (`TERM_PROGRAM`, plus `REX_BLOCK` or `TERN_PANE`), not from which CLIs are installed. It types through `rex send` / `rex send-key` or `tern send`, so neither terminal needs a setting turned on.

Clicking the view focuses it, so the snippet goes to another terminal pane in the view's own tab: the one focused now if that isn't the view, else the one you were in just before switching to the view (at first the block the plugin opened it from, `SNIPPETS_START_PANE`), else the tab's only other terminal pane. The view follows the terminal's event stream (`rex events`, `tern events`) and records the focused pane on every focus change, so a pane you left a moment ago counts; a once-a-second check covers missed events. With several panes and none of them focused since the view started, run/fill reports "no terminal pane to write to"; click the pane you want once, then go back. `SNIPPETS_TARGET_PANE` overrides the target (a Rex block ID or label, a Tern block ID).

## Files

Everything is in `~/.config/snippets-view/`:

- `recipes/*.ottyrecipe`: the snippets themselves, in Otty's recipe format, so a file can be copied into `~/.config/otty/recipes` to use it in Otty. Writes are atomic. A file with fields this tool doesn't know is never rewritten.
- `groups.json`: groups, manual assignments (`"none"` pins a snippet to Ungrouped), item colors and UI state. A corrupt file is renamed to `groups.json.bad`.
- `trash/`: deleted recipes, named `<timestamp>-<id>.ottyrecipe`.
- `.version`, `snippets-view.bak`: the tag install.sh installed and the build before it.

Changes made to the files by hand are picked up within a second.

## Development

```sh
go vet ./... && go test ./...
go build -o /tmp/snippets-view .
```

A universal binary for sharing (arm64 + x86_64 on macOS):

```sh
mkdir -p dist
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/arm64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/amd64 .
lipo -create dist/arm64 dist/amd64 -output dist/snippets-view
rm dist/arm64 dist/amd64
ditto -c -k --keepParent dist/snippets-view dist/snippets-view.zip
```

`-s -w` drops the symbol table and DWARF data (21 MB → 16 MB); the zip is about 5.4 MB.

Most of the size is the syntax highlighter: chroma's `lexers` package embeds all 296 lexer definitions (about 5 MB on its own), and any single import of it pulls them all in. Shipping only a handful of lexers would need our own small `embed.FS` and registry, which costs auto-detection, so the full set stays.

`internal/noquery/` must stay imported by `main.go`. Bubble Tea's `init` asks the terminal for its background color and waits up to 5s for an answer; a terminal that never answers leaves the panel blank that long. `noquery` answers first. Import order can't guarantee which one runs first now that the module path is `github.com/…/snippets-view`, so treat it as a race in our favor: the renderer keeps whichever answer it gets first.

`main.go` only starts the program; the view is `internal/app/`. Code map: `store.go` (recipe and metadata files), `migrate.go` (moving data out of Otty's folders), `plugins.go` (`rex`/`tern install`; the plugin files are in `plugins/`), `meta.go` (grouping rules, talking to Otty), `host.go` (which terminal runs the view, picking the target pane), `herdr.go` / `rex.go` / `tern.go` (the other terminals), `model.go` (state, rows, layout), `update.go` (keys, mouse), `actions.go`, `view.go` / `detail.go` (rendering), `highlight.go`, `form.go`, `i18n.go` (all UI strings). `dist/` holds shareable builds, not sources.

## Share it

Send a colleague the install line from [Install](#install). It pulls the universal (arm64 + x86_64) build from the [latest release](https://github.com/elonnzhang/snippets-view/releases/latest) and, with Otty installed, writes the config line themselves; the same line updates them later. Snippets are not bundled: each person starts with their own `~/.config/snippets-view/`, filled once from their Otty text snippets if they have any. In Otty, sending to a pane needs `ipc-allow-send-keys = true`, which the script leaves to them.

To install by hand instead, download the zip from that release (`snippets-view.zip`, or `otty-snippets-view.zip` for releases before the rename), unzip it, put the binary at `~/.local/bin/snippets-view`, and add:

```toml
details-view = 'id="snippets" kind="tui" title="Snippets" icon="file" command="/Users/you/.local/bin/snippets-view" mobile="false"'
```

An agent can do the install from the prompt in [SETUP-PROMPT.md](SETUP-PROMPT.md). If Gatekeeper blocks the first launch, right-click → Open, or run `xattr -d com.apple.quarantine ~/.local/bin/snippets-view`.
