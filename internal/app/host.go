package app

// Which terminal runs the view, and where a snippet goes.
//
//   - Otty: the view sits in Otty's details panel, which is not a pane, so the
//     focused Otty pane is the target (sendSnippetOtty in meta.go).
//   - Herdr: a plugin pane started by plugins/herdr/run.sh; the target comes
//     from Herdr's invocation context (herdr.go).
//   - Rex and Tern: the view is an ordinary pane in a split. Using it focuses
//     it, so the target is the pane focused most recently in the view's own
//     tab, other than the view itself (rex.go, tern.go).
//
// The host is read from the environment the terminal gives its panes, never
// from which CLIs happen to be installed.

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type host int

const (
	hostOtty host = iota
	hostHerdr
	hostRex
	hostTern
)

// currentHost: Herdr first, because its plugin pane runs inside whichever
// terminal shows Herdr; then TERM_PROGRAM, which the innermost terminal sets;
// then each terminal's own pane variable. With no signal at all it is Otty,
// whose details panel was the only host before.
func currentHost() host {
	if inHerdr() {
		return hostHerdr
	}
	rex, tern := os.Getenv("REX_BLOCK") != "", os.Getenv("TERN_PANE") != ""
	switch os.Getenv("TERM_PROGRAM") {
	case "rex":
		if rex {
			return hostRex
		}
	case "tern":
		if tern {
			return hostTern
		}
	}
	switch {
	case os.Getenv("OTTY_PANE_ID") != "":
		return hostOtty
	case tern:
		return hostTern
	case rex:
		return hostRex
	}
	return hostOtty
}

// tabPanes is the view's own tab in Rex or Tern.
type tabPanes struct {
	focused   string   // the pane focused in the tab, possibly the view itself
	terminals []string // terminal panes in the tab other than the view
}

// focusMsg carries the pane the user worked in.
type focusMsg string

// layoutMsg says the terminal reported a focus or layout change.
type layoutMsg struct{}

// watchFocus reads which pane of the view's tab has focus, so a send made
// after clicking into the view still knows where the user was. It runs on
// every layout event and, in case an event is missed, on every tick. nil for
// hosts that name the target themselves.
func watchFocus() tea.Cmd {
	var look func() (tabPanes, error)
	switch currentHost() {
	case hostRex:
		look = rexTab
	case hostTern:
		look = ternTab
	default:
		return nil
	}
	return func() tea.Msg {
		t, err := look()
		if err != nil || !slices.Contains(t.terminals, t.focused) {
			return nil
		}
		return focusMsg(t.focused)
	}
}

// layoutEvents follows the terminal's event stream and signals on the
// returned channel each time focus may have moved: Rex sends
// session_view_changed, Tern layout_changed. Polling alone would lose a pane
// the user left less than a tick before clicking the view, and then send to
// the pane before it. The stream is restarted if it ends and stopped with
// ctx. nil for hosts without one.
func layoutEvents(ctx context.Context) <-chan struct{} {
	var argv []string
	var marker string
	switch currentHost() {
	case hostRex:
		argv, marker = []string{rexBin(), "events", "-s", os.Getenv("REX_BLOCK"), "--json"}, `"session_view_changed"`
	case hostTern:
		argv, marker = []string{ternBin(), "events"}, `"layout_changed"`
	default:
		return nil
	}
	ch := make(chan struct{}, 1)
	go func() {
		for ctx.Err() == nil {
			followEvents(ctx, argv, marker, ch)
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
	}()
	return ch
}

// followEvents runs one event stream until it ends. Signals coalesce: one
// pending signal is enough to make the model look again.
func followEvents(ctx context.Context, argv []string, marker string, ch chan<- struct{}) {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		if strings.Contains(sc.Text(), marker) {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}
	_ = cmd.Wait()
}

// waitLayout turns the next layout signal into a layoutMsg.
func waitLayout(ch <-chan struct{}) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		if _, ok := <-ch; !ok {
			return nil
		}
		return layoutMsg{}
	}
}

// paneTarget picks the pane to type into: SNIPPETS_TARGET_PANE, else the
// pane focused now, else the one focused last (SNIPPETS_START_PANE until the
// user moves), else the tab's only other terminal. "" when none of those is a
// terminal in the tab.
func paneTarget(t tabPanes, last string) string {
	if p := os.Getenv("SNIPPETS_TARGET_PANE"); p != "" {
		return p
	}
	for _, p := range []string{t.focused, last} {
		if p != "" && slices.Contains(t.terminals, p) {
			return p
		}
	}
	if len(t.terminals) == 1 {
		return t.terminals[0]
	}
	return ""
}

// sendSnippet types the snippet into the host's target pane, pressing Enter
// too when run is set. last is the pane watchFocus saw focused most recently.
func sendSnippet(s Snippet, run bool, last string) string {
	switch currentHost() {
	case hostHerdr:
		return sendSnippetHerdr(s, run)
	case hostRex:
		return sendSnippetRex(s, run, last)
	case hostTern:
		return sendSnippetTern(s, run, last)
	}
	return sendSnippetOtty(s, run)
}
