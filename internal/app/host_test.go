package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// clearHostEnv drops the variables of whichever terminal runs the tests.
func clearHostEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"HERDR_PANE_ID", "REX_BLOCK", "TERN_PANE", "OTTY_PANE_ID", "TERM_PROGRAM", "SNIPPETS_TARGET_PANE"} {
		t.Setenv(k, "")
	}
}

func TestCurrentHost(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want host
	}{
		{nil, hostOtty},
		{map[string]string{"OTTY_PANE_ID": "p_1"}, hostOtty},
		{map[string]string{"TERM_PROGRAM": "rex", "REX_BLOCK": "block:1"}, hostRex},
		{map[string]string{"TERM_PROGRAM": "tern", "TERN_PANE": "7"}, hostTern},
		// TERM_PROGRAM names the innermost terminal: Tern running inside Rex.
		{map[string]string{"TERM_PROGRAM": "tern", "TERN_PANE": "7", "REX_BLOCK": "block:1"}, hostTern},
		// TERM_PROGRAM without the pane variable is not enough.
		{map[string]string{"TERM_PROGRAM": "rex"}, hostOtty},
		{map[string]string{"TERM_PROGRAM": "xterm", "REX_BLOCK": "block:1"}, hostRex},
		{map[string]string{"HERDR_PANE_ID": "w1:p1", "TERM_PROGRAM": "rex", "REX_BLOCK": "block:1"}, hostHerdr},
	}
	for _, c := range cases {
		clearHostEnv(t)
		for k, v := range c.env {
			t.Setenv(k, v)
		}
		if got := currentHost(); got != c.want {
			t.Errorf("%v: host = %d, want %d", c.env, got, c.want)
		}
	}
}

func TestPaneTarget(t *testing.T) {
	clearHostEnv(t)
	two := tabPanes{focused: "self", terminals: []string{"a", "b"}}
	if got := paneTarget(tabPanes{focused: "b", terminals: []string{"a", "b"}}, "a"); got != "b" {
		t.Fatalf("focused other pane = %q", got)
	}
	if got := paneTarget(two, "a"); got != "a" {
		t.Fatalf("last focused = %q", got)
	}
	if got := paneTarget(two, "gone"); got != "" {
		t.Fatalf("closed pane, two candidates = %q", got)
	}
	if got := paneTarget(tabPanes{focused: "self", terminals: []string{"a"}}, ""); got != "a" {
		t.Fatalf("only other pane = %q", got)
	}
	if got := paneTarget(tabPanes{focused: "self"}, ""); got != "" {
		t.Fatalf("view alone = %q", got)
	}
	t.Setenv("SNIPPETS_TARGET_PANE", "x")
	if got := paneTarget(two, "a"); got != "x" {
		t.Fatalf("override = %q", got)
	}
}

const rexSession = `{"windows":[
 {"window_id":"window:other","focused_block_id":"block:o1","layers":[{"blocks":[{"block_id":"block:o1","creator_name":"com.superlogical.terminal"}]}]},
 {"window_id":"window:mine","focused_block_id":"block:self","layers":[
  {"kind":"tiled","blocks":[{"block_id":"block:self","creator_name":"com.superlogical.terminal"},{"block_id":"block:sh","creator_name":"com.superlogical.terminal"}]},
  {"kind":"floating","blocks":[{"block_id":"block:web","creator_name":"com.superlogical.browser"}]}]}]}`

func TestParseRexTab(t *testing.T) {
	got, err := parseRexTab([]byte(rexSession), "block:self")
	if err != nil || got.focused != "block:self" || strings.Join(got.terminals, ",") != "block:sh" {
		t.Fatalf("got %+v %v", got, err)
	}
	if _, err := parseRexTab([]byte(rexSession), "block:none"); err == nil {
		t.Fatal("missing block must fail")
	}
}

const ternInspect = `{"sessions":[{"id":4,"tabs":[
 {"id":10,"blocks":[{"id":11,"live":true,"focused":true}]},
 {"id":20,"blocks":[{"id":21,"live":false,"focused":false},{"id":22,"live":true,"focused":false},{"id":23,"live":true,"focused":true}]}]}]}`

func TestParseTernTab(t *testing.T) {
	got, err := parseTernTab([]byte(ternInspect), "23")
	if err != nil || got.focused != "23" || strings.Join(got.terminals, ",") != "22" {
		t.Fatalf("got %+v %v", got, err)
	}
}

// fakeCLI writes a script named name that logs each call's arguments, and its
// stdin after "<", and answers inspect calls with reply.
func fakeCLI(t *testing.T, name, reply string) (dir, log string) {
	t.Helper()
	dir = t.TempDir()
	log = filepath.Join(dir, "calls")
	answer := filepath.Join(dir, "reply.json")
	if err := os.WriteFile(answer, []byte(reply), 0o644); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
case "$*" in
*inspect*) cat ` + answer + `; exit 0 ;;
esac
printf '%s\n' "$*" >> ` + log + `
in=$(cat)
[ -z "$in" ] || printf '<%s\n' "$in" >> ` + log + `
`
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, log
}

func readCalls(t *testing.T, log string) string {
	t.Helper()
	raw, _ := os.ReadFile(log)
	os.Remove(log)
	return strings.TrimSpace(string(raw))
}

func TestSendSnippetRex(t *testing.T) {
	clearHostEnv(t)
	dir, log := fakeCLI(t, "rex", rexSession)
	t.Setenv("REX_BIN_DIR", dir)
	t.Setenv("REX_BLOCK", "block:self")
	t.Setenv("TERM_PROGRAM", "rex")
	lang = "en"

	if got := sendSnippet(Snippet{Text: "-n \"$x\"\necho b"}, true, ""); got != tr("send.ran") {
		t.Fatalf("run = %q", got)
	}
	want := "send -s block:sh -b block:sh\n<-n \"$x\"\necho b\nsend-key -s block:sh -b block:sh enter"
	if got := readCalls(t, log); got != want {
		t.Fatalf("calls = %q", got)
	}
	if got := sendSnippet(Snippet{Text: "ls"}, false, ""); got != tr("send.filled") {
		t.Fatalf("fill = %q", got)
	}
	if got := readCalls(t, log); got != "send -s block:sh -b block:sh\n<ls" {
		t.Fatalf("fill calls = %q", got)
	}
}

func TestSendSnippetTern(t *testing.T) {
	clearHostEnv(t)
	dir, log := fakeCLI(t, "tern", ternInspect)
	t.Setenv("TERN_EXE", filepath.Join(dir, "tern"))
	t.Setenv("TERN_PANE", "23")
	t.Setenv("TERM_PROGRAM", "tern")
	lang = "en"

	if got := sendSnippet(Snippet{Text: "--json"}, true, ""); got != tr("send.ran") {
		t.Fatalf("run = %q", got)
	}
	if got := readCalls(t, log); got != "send 22 text -- --json\nsend 22 keys enter" {
		t.Fatalf("calls = %q", got)
	}
}

func TestSendSnippetNoPane(t *testing.T) {
	clearHostEnv(t)
	alone := `{"windows":[{"focused_block_id":"block:self","layers":[{"blocks":[{"block_id":"block:self","creator_name":"com.superlogical.terminal"}]}]}]}`
	dir, log := fakeCLI(t, "rex", alone)
	t.Setenv("REX_BIN_DIR", dir)
	t.Setenv("REX_BLOCK", "block:self")
	lang = "en"
	if got := sendSnippet(Snippet{Text: "ls"}, true, ""); got != tr("send.nopane") {
		t.Fatalf("alone = %q", got)
	}
	if got := readCalls(t, log); got != "" {
		t.Fatalf("must not type into the view itself: %q", got)
	}
}

func TestWatchFocus(t *testing.T) {
	clearHostEnv(t)
	if watchFocus() != nil {
		t.Fatal("Otty names its target itself")
	}
	focused := strings.Replace(rexSession, `"focused_block_id":"block:self"`, `"focused_block_id":"block:sh"`, 1)
	dir, _ := fakeCLI(t, "rex", focused)
	t.Setenv("REX_BIN_DIR", dir)
	t.Setenv("REX_BLOCK", "block:self")
	m := ctxTestModel(t)
	m.Update(watchFocus()())
	if m.lastPane != "block:sh" {
		t.Fatalf("lastPane = %q", m.lastPane)
	}
	// Focus on the view itself keeps the pane seen before.
	os.WriteFile(filepath.Join(dir, "reply.json"), []byte(rexSession), 0o644)
	if msg := watchFocus()(); msg != nil {
		t.Fatalf("self focus = %v", msg)
	}
}

func TestLayoutEvents(t *testing.T) {
	clearHostEnv(t)
	if layoutEvents(context.Background()) != nil {
		t.Fatal("Otty has no event stream to follow")
	}
	dir := t.TempDir()
	script := `#!/bin/sh
[ "$1" = events ] || exit 1
echo '{"type":"session_event","payload":{"event":{"type":"client_connected"}}}'
sleep 0.2
echo '{"type":"session_event","payload":{"event":{"type":"session_view_changed","payload":{"revision":4}}}}'
exec sleep 5
`
	if err := os.WriteFile(filepath.Join(dir, "rex"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REX_BIN_DIR", dir)
	t.Setenv("REX_BLOCK", "block:self")
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	ch := layoutEvents(ctx)
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatal("no signal for session_view_changed")
	}
	select {
	case <-ch:
		t.Fatal("client_connected must not signal")
	case <-time.After(300 * time.Millisecond):
	}
	if waitLayout(nil) != nil {
		t.Fatal("no channel, no command")
	}
}
