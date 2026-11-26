#!/bin/sh
# Install or update snippets-view from a GitHub release into ~/.local/bin, and
# register it as Otty's details-panel view when Otty is installed. Run it again
# later to update. Data lives in ~/.config/snippets-view; an install from the
# Otty era (~/.config/otty/views/otty-snippets-view) is moved there.
#
#   curl -fsSL https://raw.githubusercontent.com/elonnzhang/snippets-view/main/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- --version v1.1.0
#   sh install.sh --check                    # only report installed vs latest
#   sh install.sh --from dev                 # build this checkout, install, refresh
#   sh install.sh --from ./snippets-view       # install a local build
#
# Variables:
#   FORCE=1             the same as --force, for the piped form, e.g.
#                       curl -fsSL .../install.sh | FORCE=1 sh
#
# Options:
#   --dir <path>        where the binary goes (default ~/.local/bin)
#   --version <tag>     release tag to install (default: the latest release)
#   --from <binary>     install this file instead of downloading a release;
#                       --from dev builds the checkout the script sits in
#   --check             print the installed and latest tags, then exit
#   --force             reinstall even when already on that tag
#   --no-config         only install the binary; leave Otty's config alone
#                       (also what happens when Otty is not installed)
#   --no-restart        don't stop a running view (it keeps the old build until reopened)
#   --config-file <p>   read/write this config instead of Otty's own (skips reload)
#   -h, --help          show this text
#
# The script never turns on ipc-allow-send-keys: that switch is the user's call,
# so it only prints a reminder when the switch is off.
set -eu

REPO=elonnzhang/snippets-view
ASSET=snippets-view.zip
OLD_ASSET=otty-snippets-view.zip # releases made before the rename
BIN=snippets-view
OLD_BIN=otty-snippets-view

# Reinstall even when already on that tag; --force does the same.
FORCE=${FORCE:-0}

dir="${SNIPPETS_BIN_DIR:-$HOME/.local/bin}"
# .version and the previous build live with the data, not in the bin folder.
state="${SNIPPETS_HOME:-$HOME/.config/snippets-view}"
legacy="$HOME/.config/otty/views/otty-snippets-view"
tag=""
from=""
do_config=1
restart=1
config_file=""
force=$FORCE
check=0

say() { printf '%s\n' "$*"; }
warn() { printf 'warning: %s\n' "$*" >&2; }
die() { printf 'error: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'TEXT'
Install or update snippets-view from a GitHub release into ~/.local/bin, and
register it as Otty's details-panel view when Otty is installed. Data lives in
~/.config/snippets-view.

  curl -fsSL https://raw.githubusercontent.com/elonnzhang/snippets-view/main/install.sh | sh
  curl -fsSL .../install.sh | sh -s -- --version v1.1.0
  sh install.sh --check
  sh install.sh --from dev
  sh install.sh --from ./snippets-view

  --dir <path>        where the binary goes (default ~/.local/bin)
  --version <tag>     release tag to install (default: the latest release)
  --from <binary>     install this file instead of downloading a release;
                      --from dev builds the checkout the script sits in
  --check             print the installed and latest tags, then exit
  --force             reinstall even when already on that tag
  --no-config         only install the binary; leave Otty's config alone
  --no-restart        don't stop a running view
  --config-file <p>   read/write this config instead of Otty's own (skips reload)
  -h, --help          show this text
TEXT
}

while [ $# -gt 0 ]; do
  case "$1" in
    --dir) [ $# -ge 2 ] || die "--dir needs a path"; dir=$2; shift 2 ;;
    --version) [ $# -ge 2 ] || die "--version needs a tag"; tag=$2; shift 2 ;;
    --from) [ $# -ge 2 ] || die "--from needs a binary"; from=$2; shift 2 ;;
    --config-file) [ $# -ge 2 ] || die "--config-file needs a path"; config_file=$2; shift 2 ;;
    --check) check=1; shift ;;
    --no-config) do_config=0; shift ;;
    --no-restart) restart=0; shift ;;
    --force) force=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown option: $1" ;;
  esac
done

[ -n "$dir" ] || die "install directory is empty"
case "$dir" in /*) ;; *) die "--dir must be absolute: $dir" ;; esac
bin="$dir/$BIN"
installed=$(cat "$state/.version" 2>/dev/null || echo "")

# --from dev builds the checkout this script sits in. When piped, sh sets $0 to
# "sh", so fall back to the working directory.
src_dir=""
if [ "$from" = dev ]; then
  command -v go >/dev/null 2>&1 || die "--from dev needs go on PATH"
  case "$0" in
    */*) src_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd) ;;
    *) src_dir=$PWD ;;
  esac
  [ -f "$src_dir/go.mod" ] || die "no go.mod in $src_dir; --from dev builds the checkout, so run it from one or pass a binary path"
fi

# Otty is optional. A shell without Otty's integration has no `otty` on PATH,
# so the CLI inside the app bundle counts too.
otty_bin=$(command -v otty 2>/dev/null || true)
[ -n "$otty_bin" ] || [ ! -x /Applications/Otty.app/Contents/MacOS/otty-cli ] || otty_bin=/Applications/Otty.app/Contents/MacOS/otty-cli
if [ "$do_config" = 1 ] && [ -z "$otty_bin" ]; then
  [ -z "$config_file" ] || die "--config-file needs the otty CLI, which was not found"
  say "Otty not found; installing the binary only"
  do_config=0
fi
command -v curl >/dev/null 2>&1 || die "curl is required"

# The redirect names the latest tag; it needs no API token and has no rate limit.
latest() {
  curl -fsSI -o /dev/null -w '%{redirect_url}' "https://github.com/$REPO/releases/latest" 2>/dev/null \
    | sed 's#.*/tag/##; s#/$##'
}

if [ "$check" = 1 ]; then
  want="${tag:-local}"
  [ -n "$from" ] || want=$(latest) || true
  [ -n "$want" ] || die "could not reach GitHub to find the latest release"
  printf 'installed: %s\nlatest:    %s\n' "${installed:-unknown}" "$want"
  if [ "$installed" = "$want" ]; then
    say "up to date"
  else
    say "update available: sh install.sh"
  fi
  exit 0
fi

# ---- fetch --------------------------------------------------------------------

if [ -z "$from" ]; then
  [ -n "$tag" ] || tag=$(latest) || true
  [ -n "$tag" ] || die "could not reach GitHub to find the latest release; pass --version <tag>"
fi

# Already on that tag: skip the download, but still check the config and the
# running view below, since either may be what's out of date.
skip=0
if [ "$force" != 1 ] && [ -z "$from" ] && [ -n "$installed" ] && [ "$installed" = "$tag" ] && [ -x "$bin" ]; then
  say "already on $tag"
  skip=1
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/otty-snippets.XXXXXX")
trap 'rm -rf "$tmp"' EXIT INT TERM

src_bin=""
if [ "$skip" = 1 ]; then
  :
elif [ -n "$from" ] && [ "$from" != dev ]; then
  [ -f "$from" ] || die "no such file: $from"
  src_bin=$from
  [ -n "$tag" ] || tag=local
elif [ "$from" = dev ]; then
  # Local build: the host architecture only (no lipo round-trip), and a tag
  # that names the checkout so .version says where the binary came from.
  say "building $src_dir"
  ( cd "$src_dir" && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$tmp/$BIN" . ) \
    || die "go build failed"
  src_bin="$tmp/$BIN"
  [ -n "$tag" ] || tag="dev-$(cd "$src_dir" && git rev-parse --short HEAD 2>/dev/null || echo local)"
else
  # Releases before the rename ship otty-snippets-view.zip.
  got=""
  for a in "$ASSET" "$OLD_ASSET"; do
    url="https://github.com/$REPO/releases/download/$tag/$a"
    say "downloading $url"
    # Check the status code: curl 8.14 exits 0 after a 404 when --retry is
    # given, even with -f.
    code=$(curl -sSL --retry 2 -o "$tmp/release.zip" -w '%{http_code}' "$url" 2>/dev/null || true)
    if [ "$code" = 200 ] && [ -s "$tmp/release.zip" ]; then
      got=$a
      break
    fi
    say "  not found (HTTP ${code:-error})"
  done
  [ -n "$got" ] || die "download failed: neither $ASSET nor $OLD_ASSET in release $tag"
  mkdir -p "$tmp/unpacked"
  if ! unzip -q "$tmp/release.zip" -d "$tmp/unpacked"; then
    die "could not unzip $got"
  fi
  # The binary has been ./otty-snippets-view, ./dist/otty-snippets-view and
  # ./snippets-view; find it by name so every layout works. It is installed
  # as snippets-view either way.
  src_bin=$(find "$tmp/unpacked" -type f \( -name "$BIN" -o -name "$OLD_BIN" \) | head -n 1)
  [ -n "$src_bin" ] || die "$got does not contain a $BIN binary"
fi

if [ "$skip" = 0 ]; then
  if command -v file >/dev/null 2>&1; then
    file "$src_bin" | grep -q 'Mach-O' || die "not a macOS binary: $src_bin"
  fi

  # ---- install ----------------------------------------------------------------

  mkdir -p "$dir" "$state"
  if [ -x "$bin" ]; then
    cp -p "$bin" "$state/$BIN.bak"
    say "kept the previous build as $state/$BIN.bak"
  fi
  cp "$src_bin" "$bin.new"
  chmod 755 "$bin.new"
  mv "$bin.new" "$bin"
  # Downloaded archives carry the quarantine flag; this binary has no signature
  # to clear it, so drop it here instead of failing on first launch.
  xattr -d com.apple.quarantine "$bin" 2>/dev/null || true
  printf '%s\n' "$tag" > "$state/.version"
  say "installed $bin ($tag)"
fi

# ---- move the data -------------------------------------------------------------

# groups.json and trash/ leave the Otty-era folder, and Otty's text snippets are
# copied once into ~/.config/snippets-view/recipes. The binary does the work,
# the same as on its own first start, and never overwrites what is already there.
# This runs with or without Otty: data from an Otty install carries over to Rex,
# Tern or Herdr, which all read ~/.config/snippets-view.
# A release from before the move has no migrate command (it would start the
# view instead), and keeps using the old folder itself.
can_migrate=0
if "$bin" --help 2>/dev/null | grep -q '^  snippets-view migrate'; then
  can_migrate=1
fi
if [ -z "${SNIPPETS_HOME:-}" ] && [ "$can_migrate" = 1 ]; then
  moved=$("$bin" migrate) || die "moving the data to $state failed; the old folder $legacy is untouched"
  printf '%s\n' "$moved" | sed 's/^/  /'
elif [ "$can_migrate" = 0 ]; then
  warn "$tag predates ~/.config/snippets-view; its data stays in $legacy until a newer release moves it"
fi

# views lists the pids of running copies of $bin, and of the Otty-era binary
# so that a panel still running it is retired too.
views() {
  ps -axo pid=,command= | awk -v b="$bin" -v o="$legacy/$OLD_BIN" '$2 == b || $2 == o {print $1}'
}

# ---- configure Otty -----------------------------------------------------------

if [ "$do_config" = 1 ]; then
  otty_config() {
    if [ -n "$config_file" ]; then
      "$otty_bin" --config-file "$config_file" config "$@"
    else
      "$otty_bin" config "$@"
    fi
  }

  # details-view is a list key: `config get` prints one view per line and
  # `config set` takes the whole list back. Only our entry is rewritten (or
  # added at the end); the other views are written back as they were.
  current=""
  if [ -n "$config_file" ] && [ ! -e "$config_file" ]; then
    : # a missing override file is an empty config
  else
    current=$(otty_config get details-view 2>/dev/null) || die "could not read details-view from the Otty config"
  fi
  # "snippets-view" also matches the old name, otty-snippets-view.
  ours=$(printf '%s\n' "$current" | grep -F -e snippets-view -e 'id="snippets"' | head -n 1)

  lang=""
  if [ -n "$ours" ]; then
    lang=$(printf '%s\n' "$ours" | sed -n 's/.*--lang[= ]\([A-Za-z_-]*\).*/\1/p')
    case "$lang" in
      zh|cn|zh-cn|zh_cn|chinese|中文) lang=cn ;;
      en|en-us) lang=en ;;
      *) [ -z "$lang" ] || lang= ;;
    esac
  fi

  # Otty starts a view when the panel opens and restarts it only when its
  # command changes; a config reload alone leaves the old process running. So
  # the command alternates between two spellings of the same language flag,
  # which makes every run (even on the same tag) bring up a fresh copy.
  [ -n "$lang" ] || lang=en
  case "$ours" in
    *"command=\"$bin --lang $lang\""*) cmd="$bin --lang=$lang" ;;
    *) cmd="$bin --lang $lang" ;;
  esac
  fresh="id=\"snippets\" kind=\"tui\" title=\"Snippets\" icon=\"command\" command=\"$cmd\" mobile=\"false\""

  # awk gets the values through the environment, so no character in a path is
  # read as a regex or a replacement pattern. An entry of ours without a
  # command= field is replaced by a fresh one. Otty only accepts double-quoted
  # field values, so those are the only ones matched.
  want=$(printf '%s\n' "$current" | CMD="$cmd" FRESH="$fresh" awk '
    NF == 0 { next }
    index($0, "snippets-view") || index($0, "id=\"snippets\"") {
      found = 1
      if (match($0, /command="[^"]*"/)) $0 = substr($0, 1, RSTART - 1) "command=\"" ENVIRON["CMD"] "\"" substr($0, RSTART + RLENGTH)
      else $0 = ENVIRON["FRESH"]
    }
    { print }
    END { if (!found) print ENVIRON["FRESH"] }')

  before=$(views)
  otty_config set details-view "$want" >/dev/null
  say "details-view = $(printf '%s\n' "$want" | grep -F -e snippets-view | head -n 1)"
  kept=$(printf '%s\n' "$want" | grep -c -v -F -e snippets-view || true)
  [ "$kept" = 0 ] || say "kept the other $kept details-view entries"
  if [ -z "$config_file" ]; then
    "$otty_bin" config reload >/dev/null 2>&1 || warn "could not ask Otty to reload its config"
  fi

  send_keys=$(otty_config get ipc-allow-send-keys 2>/dev/null || true)
  if [ "$send_keys" != "true" ]; then
    say ""
    say "note: ipc-allow-send-keys is off, so run/fill will answer \"rejected\"."
    say "      Turning it on is your decision: set ipc-allow-send-keys = true in the Otty config."
  fi
fi

# ---- refresh the panel --------------------------------------------------------

if [ "$restart" = 1 ] && [ "$do_config" = 1 ] && [ -z "$config_file" ] && [ -n "${before:-}" ]; then
  # Wait for Otty to start the new command, then retire whatever is left of the
  # old one. If nothing new appears the panel is closed or busy: leave the old
  # process alone rather than blank a panel that is on screen.
  fresh=""
  i=0
  while [ $i -lt 50 ]; do
    for p in $(views); do
      case " $(echo $before) " in *" $p "*) ;; *) fresh=$p ;; esac
    done
    [ -n "$fresh" ] && break
    sleep 0.1
    i=$((i + 1))
  done
  if [ -n "$fresh" ]; then
    for p in $before; do kill "$p" 2>/dev/null || true; done
    say ""
    say "The details panel was restarted on the new build."
  else
    say ""
    say "Otty did not restart the view; press ⌘⇧R twice (close, then open) to load it."
  fi
elif [ "$do_config" = 1 ] && [ -z "$config_file" ]; then
  say ""
  say "Open the details panel with ⌘⇧R; it will start the new build."
fi

# ---- retire the Otty-era folder -------------------------------------------------

# Once Otty's details-view points at the new binary and the data has moved, the
# old folder holds only the old binary and its install record. It goes to the
# Trash, not rm, so it can be put back. Anything else left there keeps it: a
# groups.json there means a view still running the old binary saved after the
# move, and its changes would be lost. Without Otty config the folder stays, as
# Otty may still point at the old binary.
if [ -d "$legacy" ] && [ "$can_migrate" = 1 ] && [ "$do_config" = 1 ] && [ -z "$config_file" ] && [ -z "${SNIPPETS_HOME:-}" ]; then
  leftovers() {
    for f in "$legacy"/.* "$legacy"/*; do
      [ -e "$f" ] || continue
      case "${f##*/}" in
        .|..|"$OLD_BIN"|"$OLD_BIN.bak"|.version|.DS_Store) ;;
        *) printf '%s\n' "${f##*/}" ;;
      esac
    done
  }
  rest=$(leftovers)
  if [ -z "$rest" ]; then
    to="$HOME/.Trash/otty-snippets-view-$(date +%Y%m%d-%H%M%S)"
    mkdir -p "$HOME/.Trash"
    mv "$legacy" "$to" && say "" && say "moved the old folder $legacy to $to"
  else
    say ""
    say "kept $legacy: it still holds $(printf '%s\n' "$rest" | tr '\n' ' ')"
  fi
fi

# Rex and Tern open the view from a key through a plugin; installing one
# changes the terminal's own config, so it is left to the user.
rex_cli="${REX_BIN_DIR:+$REX_BIN_DIR/rex}"
[ -n "$rex_cli" ] || rex_cli="$HOME/Library/Application Support/com.superlogical.rex/RexServer/Versions/Current/Rex Server.app/Contents/MacOS/rex"
if [ "$can_migrate" = 1 ] && { [ -x "$rex_cli" ] || [ -d /Applications/Rex.app ]; }; then
  say ""; say "Rex: run \`$bin rex install\` to open the view from a key (alt+cmd+s)."
fi
if [ "$can_migrate" = 1 ] && { command -v tern >/dev/null 2>&1 || [ -d /Applications/Tern.app ]; }; then
  say ""; say "Tern: run \`$bin tern install\` to open the view from a key (ctrl+alt+s)."
fi

case ":$PATH:" in
  *":$dir:"*) ;;
  *) say ""; say "note: $dir is not on PATH; add it to run snippets-view from a shell (Otty uses the full path)." ;;
esac
