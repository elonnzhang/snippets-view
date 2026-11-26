package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWithRexBlock(t *testing.T) {
	other := "-- >>> leaf >>>\ndofile(\"leaf\")\n-- <<< leaf <<<\n"
	block := rexBlock("/p/init.lua", "/bin/snippets-view", "alt+cmd+s")
	got, found := withRexBlock(other, block)
	if found || got != other+"\n"+block {
		t.Fatalf("append:\n%s", got)
	}
	again, found := withRexBlock(got, rexBlock("/p/init.lua", "/new/snippets-view", ""))
	if !found || strings.Count(again, rexBlockStart) != 1 || !strings.Contains(again, "/new/snippets-view") ||
		strings.Contains(again, "key =") || !strings.HasPrefix(again, other) {
		t.Fatalf("replace:\n%s", again)
	}
	removed, found := withRexBlock(again, "")
	if !found || removed != other {
		t.Fatalf("remove = %q", removed)
	}
	if _, found := withRexBlock(other, ""); found {
		t.Fatal("nothing to remove")
	}
}

func TestLuaString(t *testing.T) {
	if got := luaString(`/a "b"\c`); got != `"/a \"b\"\\c"` {
		t.Fatalf("got %s", got)
	}
}

// fakeTool writes a script that logs its arguments and runs extra.
func fakeTool(t *testing.T, dir, name, extra string) string {
	t.Helper()
	log := filepath.Join(dir, name+".log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> " + log + "\n" + extra
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return log
}

func TestRexInstall(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "rex", "init.lua")
	writeFile(t, cfg, "-- mine\nrex.bind(\"ctrl+f\", \"find\")\n")
	t.Setenv("REX_CONFIG", cfg)
	bin := t.TempDir()
	t.Setenv("REX_BIN_DIR", bin)
	log := fakeTool(t, bin, "rex", "")

	if err := rexInstall("alt+cmd+s", true); err != nil {
		t.Fatal(err)
	}
	plugin := filepath.Join(dir, "rex", "plugins", "snippets", "init.lua")
	if raw, _ := os.ReadFile(plugin); !strings.Contains(string(raw), `name = "snippets"`) {
		t.Fatalf("plugin file = %.80s", raw)
	}
	raw, _ := os.ReadFile(cfg)
	if !strings.HasPrefix(string(raw), "-- mine\n") || !strings.Contains(string(raw), `dofile("`+plugin+`")`) ||
		!strings.Contains(string(raw), `key = "alt+cmd+s"`) {
		t.Fatalf("init.lua:\n%s", raw)
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "config check "+cfg+".snippets-view.check.lua") ||
		!strings.HasSuffix(strings.TrimSpace(string(calls)), "config reload") {
		t.Fatalf("calls = %s", calls)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "rex", "*.snippets-view.*")); len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}

	if err := rexInstall("alt+cmd+s", false); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(cfg); strings.Count(string(raw), rexBlockStart) != 1 {
		t.Fatalf("second install duplicated the block:\n%s", raw)
	}

	if err := rexUninstall(false); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(cfg); string(raw) != "-- mine\nrex.bind(\"ctrl+f\", \"find\")\n" || exists(plugin) {
		t.Fatalf("uninstall left:\n%s (plugin there: %v)", raw, exists(plugin))
	}
}

func TestRexInstallRejected(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "init.lua")
	writeFile(t, cfg, "-- mine\n")
	t.Setenv("REX_CONFIG", cfg)
	t.Setenv("REX_BIN_DIR", dir)
	fakeTool(t, dir, "rex", "echo 'bad config' >&2; exit 1\n")
	if err := rexInstall("alt+cmd+s", true); err == nil || !strings.Contains(err.Error(), "bad config") {
		t.Fatalf("err = %v", err)
	}
	if raw, _ := os.ReadFile(cfg); string(raw) != "-- mine\n" {
		t.Fatalf("init.lua changed after a failed check:\n%s", raw)
	}
}

func TestTernInstall(t *testing.T) {
	dir := t.TempDir()
	got := filepath.Join(dir, "got")
	// Copy what Tern is asked to install before the temp folder goes away.
	log := fakeTool(t, dir, "tern", `[ "$1" = plugin ] && [ "$2" = install ] && cp -R "$3" `+got+"\n")
	t.Setenv("TERN_EXE", filepath.Join(dir, "tern"))

	if err := ternInstall(); err != nil {
		t.Fatal(err)
	}
	calls, _ := os.ReadFile(log)
	if !strings.HasPrefix(string(calls), "plugin install ") || !strings.Contains(string(calls), " --force") {
		t.Fatalf("calls = %s", calls)
	}
	if manifest, _ := os.ReadFile(filepath.Join(got, "plugin.toml")); !strings.Contains(string(manifest), `id = "snippets-view"`) {
		t.Fatalf("manifest = %s", manifest)
	}
	src, _ := os.ReadFile(filepath.Join(got, "window.luau"))
	if !strings.Contains(string(src), `local BIN = `+luaString(selfPath())) {
		t.Fatalf("binary path not written into window.luau")
	}
	if err := runPlugin("tern", []string{"install", "--key", "x"}); err == nil {
		t.Fatal("--key must be refused for Tern")
	}
}
