package app

// Rex adapter: the view runs in a Rex block (REX_BLOCK names it) and types
// into another terminal block of the same window through the rex CLI.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const rexTerminal = "com.superlogical.terminal"

// rexBin: Rex puts its CLI's directory in REX_BIN_DIR for every block; the
// command on PATH is often only a shell alias, which a child process can't see.
func rexBin() string {
	if d := os.Getenv("REX_BIN_DIR"); d != "" {
		return filepath.Join(d, "rex")
	}
	if p, err := exec.LookPath("rex"); err == nil {
		return p
	}
	// Outside Rex, `rex` is often only a shell alias for the server's CLI.
	return filepath.Join(home(), "Library/Application Support/com.superlogical.rex/RexServer/Versions/Current/Rex Server.app/Contents/MacOS/rex")
}

// rexRun runs the CLI; on failure the error carries Rex's own message.
func rexRun(stdin string, args ...string) ([]byte, error) {
	cmd := exec.Command(rexBin(), args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New(firstNonEmpty(strings.TrimSpace(stderr.String()), err.Error()))
	}
	return out, nil
}

// rexTab reads the window that holds the view's block. A full block ID also
// names its session, so this works whichever session the app is showing.
func rexTab() (tabPanes, error) {
	self := os.Getenv("REX_BLOCK")
	out, err := rexRun("", "session", "inspect", self, "--json")
	if err != nil {
		return tabPanes{}, err
	}
	return parseRexTab(out, self)
}

func parseRexTab(out []byte, self string) (tabPanes, error) {
	var s struct {
		Windows []struct {
			Focused string `json:"focused_block_id"`
			Layers  []struct {
				Blocks []struct {
					ID      string `json:"block_id"`
					Creator string `json:"creator_name"`
				} `json:"blocks"`
			} `json:"layers"`
		} `json:"windows"`
	}
	if err := json.Unmarshal(out, &s); err != nil {
		return tabPanes{}, err
	}
	for _, w := range s.Windows {
		var t tabPanes
		mine := false
		for _, l := range w.Layers {
			for _, b := range l.Blocks {
				switch {
				case b.ID == self:
					mine = true
				case b.Creator == rexTerminal:
					t.terminals = append(t.terminals, b.ID)
				}
			}
		}
		if mine {
			t.focused = w.Focused
			return t, nil
		}
	}
	return tabPanes{}, fmt.Errorf("block %s not found", self)
}

// sendSnippetRex types the snippet through stdin, so text that starts with a
// dash can't be read as a flag. Enter is a separate key press.
func sendSnippetRex(s Snippet, run bool, last string) string {
	t, err := rexTab()
	if err != nil {
		return fmt.Sprintf(tr("send.failed"), err)
	}
	pane := paneTarget(t, last)
	if pane == "" {
		return tr("send.nopane")
	}
	// A full block ID names its session; a label from SNIPPETS_TARGET_PANE is
	// looked up in the view's own session.
	scope := pane
	if !strings.HasPrefix(pane, "block:") {
		scope = os.Getenv("REX_BLOCK")
	}
	if text := expand(s.Text); text != "" {
		if _, err := rexRun(text, "send", "-s", scope, "-b", pane); err != nil {
			return fmt.Sprintf(tr("send.failed"), err)
		}
	}
	if !run {
		return tr("send.filled")
	}
	if _, err := rexRun("", "send-key", "-s", scope, "-b", pane, "enter"); err != nil {
		return fmt.Sprintf(tr("send.failed"), err)
	}
	return tr("send.ran")
}
