#!/bin/sh
# Herdr entrypoint for the Snippets pane. Herdr runs the command with the
# plugin's root as the working directory and passes this pane's ids in the
# environment, so the binary lives next to the sources two levels up.
set -eu
here="$(cd "$(dirname "$0")" && pwd)"
bin="$here/.build/snippets-view"
src="$here/../.."

if [ ! -x "$bin" ] || [ -n "$(find "$src" -name '*.go' -not -path '*/.build/*' -newer "$bin" -print -quit)" ]; then
  if ! sh "$here/build.sh"; then
    if [ -x "$bin" ]; then
      # A stale binary beats an empty pane.
      exec "$bin" "$@"
    fi
    echo "snippets-view: build failed; keeping the pane open so the error is readable."
    sleep 10
    exit 1
  fi
fi

exec "$bin" "$@"
