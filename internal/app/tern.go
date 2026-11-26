package app

// Tern adapter: the view runs in a Tern block (TERN_PANE names it) and types
// into another terminal block of the same tab through the tern CLI.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ternBin: Tern sets TERN_EXE in its panes; the app bundle is the fallback.
func ternBin() string {
	if p := os.Getenv("TERN_EXE"); p != "" {
		return p
	}
	if p, err := exec.LookPath("tern"); err == nil {
		return p
	}
	return "/Applications/Tern.app/Contents/MacOS/tern"
}

// ternRun runs the CLI; on failure the error carries Tern's own message.
func ternRun(args ...string) ([]byte, error) {
	cmd := exec.Command(ternBin(), args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New(firstNonEmpty(strings.TrimSpace(stderr.String()), err.Error()))
	}
	return out, nil
}

// ternTab reads the tab that holds the view's block. tern inspect lists the
// sessions of the window the calling pane is in.
func ternTab() (tabPanes, error) {
	out, err := ternRun("inspect", "--json")
	if err != nil {
		return tabPanes{}, err
	}
	return parseTernTab(out, os.Getenv("TERN_PANE"))
}

func parseTernTab(out []byte, self string) (tabPanes, error) {
	var d struct {
		Sessions []struct {
			Tabs []struct {
				Blocks []struct {
					ID      json.Number `json:"id"`
					Live    bool        `json:"live"`
					Focused bool        `json:"focused"`
				} `json:"blocks"`
			} `json:"tabs"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal(out, &d); err != nil {
		return tabPanes{}, err
	}
	for _, s := range d.Sessions {
		for _, tab := range s.Tabs {
			var t tabPanes
			mine := false
			for _, b := range tab.Blocks {
				id := b.ID.String()
				if b.Focused {
					t.focused = id
				}
				switch {
				case id == self:
					mine = true
				case b.Live: // boards and file blocks have no live terminal
					t.terminals = append(t.terminals, id)
				}
			}
			if mine {
				return t, nil
			}
		}
	}
	return tabPanes{}, fmt.Errorf("block %s not found", self)
}

// sendSnippetTern types the snippet as keystrokes. `--` keeps text that starts
// with a dash, or is `--json`, from being read as a flag. Enter is a separate
// key press.
func sendSnippetTern(s Snippet, run bool, last string) string {
	t, err := ternTab()
	if err != nil {
		return fmt.Sprintf(tr("send.failed"), err)
	}
	pane := paneTarget(t, last)
	if pane == "" {
		return tr("send.nopane")
	}
	if text := expand(s.Text); text != "" {
		if _, err := ternRun("send", pane, "text", "--", text); err != nil {
			return fmt.Sprintf(tr("send.failed"), err)
		}
	}
	if !run {
		return tr("send.filled")
	}
	if _, err := ternRun("send", pane, "keys", "enter"); err != nil {
		return fmt.Sprintf(tr("send.failed"), err)
	}
	return tr("send.ran")
}
