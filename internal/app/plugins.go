package app

// `snippets-view rex install|uninstall` and `snippets-view tern install|uninstall`:
// put the plugins from plugins/ (embedded in the binary) where Rex and Tern
// load them, pointed at this binary.
//
// Rex reads one init.lua. The plugin file goes to plugins/snippets/init.lua
// beside it, and init.lua gets a block between marker lines, the way leaf and
// notepad install theirs; only that block is ever rewritten or removed.
//
// Tern installs a plugin package from a folder with `tern plugin install DIR
// --force`, which copies it into Tern's plugins folder and reloads plugins.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/elonnzhang/snippets-view/plugins"
)

const (
	rexBlockStart = "-- >>> snippets-view >>>"
	rexBlockEnd   = "-- <<< snippets-view <<<"
	defaultKey    = "alt+cmd+s"  // Rex; --key changes it
	ternKey       = "ctrl+alt+s" // Tern; set in plugins/tern/window.luau, where alt+cmd+s is the preset's
	ternPluginID  = "snippets-view"
)

const pluginUsage = `Install the plugin that opens snippets-view from a key or the command palette.

Usage:
  snippets-view rex install [--key K] [--no-reload]
  snippets-view rex uninstall [--no-reload]
  snippets-view tern install
  snippets-view tern uninstall

rex install writes ~/.config/rex/plugins/snippets/init.lua ($REX_CONFIG's
folder when set) and a marked block in init.lua that loads it, then reloads
Rex's config. The action is "snippets" ("Snippets: Toggle View" in the
palette), bound to --key (default alt+cmd+s; --key "" binds none).

tern install installs the package with "tern plugin install --force"; the
command is "Snippets" in the palette, default key ctrl+alt+s.
`

func runPlugin(host string, args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(pluginUsage)
		return nil
	}
	verb, rest := args[0], args[1:]
	key, reload := defaultKey, true
	for i := 0; i < len(rest); i++ {
		switch a := rest[i]; {
		case a == "--no-reload":
			reload = false
		case a == "--key" && i+1 < len(rest):
			key = rest[i+1]
			i++
		case strings.HasPrefix(a, "--key="):
			key = strings.TrimPrefix(a, "--key=")
		case a == "-h" || a == "--help":
			fmt.Print(pluginUsage)
			return nil
		default:
			return fmt.Errorf("unknown argument %q (see snippets-view %s --help)", a, host)
		}
	}
	if host == "tern" && key != defaultKey {
		return errors.New("--key is for Rex; Tern's key is set in its keyboard settings")
	}
	switch host + " " + verb {
	case "rex install":
		return rexInstall(key, reload)
	case "rex uninstall":
		return rexUninstall(reload)
	case "tern install":
		return ternInstall()
	case "tern uninstall":
		return ternUninstall()
	}
	return fmt.Errorf("unknown command %q (see snippets-view %s --help)", host+" "+verb, host)
}

// ---- Rex ------------------------------------------------------------------------

// rexConfigPath is the file Rex reads: REX_CONFIG, else rex/init.lua in the
// XDG config folder (~/.config on macOS too).
func rexConfigPath() string {
	if p := os.Getenv("REX_CONFIG"); p != "" {
		return p
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(home(), ".config")
	}
	return filepath.Join(base, "rex", "init.lua")
}

func rexPluginPath() string {
	return filepath.Join(filepath.Dir(rexConfigPath()), "plugins", "snippets", "init.lua")
}

// luaString quotes s as a Lua string literal; other bytes pass through as is.
func luaString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`).Replace(s) + `"`
}

func rexBlock(plugin, bin, key string) string {
	opts := "bin = { " + luaString(bin) + " }"
	if key != "" {
		opts += ", key = " + luaString(key)
	}
	return rexBlockStart + "\n" +
		"-- Managed by `snippets-view rex install`; `snippets-view rex uninstall` removes it.\n" +
		"do\n" +
		"  local ok, err = pcall(function()\n" +
		"    dofile(" + luaString(plugin) + ").setup({ " + opts + " })\n" +
		"  end)\n" +
		"  if not ok then rex.log(\"warn\", \"snippets-view: \" .. tostring(err)) end\n" +
		"end\n" +
		rexBlockEnd + "\n"
}

// withRexBlock replaces the marked block in an init.lua, or appends it; an
// empty block removes it. found says whether there was one.
func withRexBlock(cfg, block string) (out string, found bool) {
	start := strings.Index(cfg, rexBlockStart)
	end := strings.Index(cfg, rexBlockEnd)
	if start < 0 || end < start {
		if block == "" {
			return cfg, false
		}
		if cfg != "" && !strings.HasSuffix(cfg, "\n") {
			cfg += "\n"
		}
		if cfg != "" {
			cfg += "\n"
		}
		return cfg + block, false
	}
	end += len(rexBlockEnd)
	if end < len(cfg) && cfg[end] == '\n' {
		end++
	}
	before, after := cfg[:start], cfg[end:]
	if block == "" && strings.HasSuffix(before, "\n\n") {
		before = before[:len(before)-1] // the blank line the install put before the block
	}
	return before + block + after, true
}

// writeAtomic replaces path through a temporary file beside it, keeping its mode.
func writeAtomic(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".snippets-view.tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func rexInstall(key string, reload bool) error {
	src, err := plugins.FS.ReadFile("rex/init.lua")
	if err != nil {
		return err
	}
	plugin, cfgPath := rexPluginPath(), rexConfigPath()
	if err := writeAtomic(plugin, src); err != nil {
		return err
	}
	old, err := os.ReadFile(cfgPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	next, found := withRexBlock(string(old), rexBlock(plugin, selfPath(), key))
	// Check the new config before Rex reads it; on failure the old file stays.
	tmp := cfgPath + ".snippets-view.check.lua"
	if err := os.WriteFile(tmp, []byte(next), 0o644); err != nil {
		return err
	}
	defer os.Remove(tmp)
	if out, err := exec.Command(rexBin(), "config", "check", tmp).CombinedOutput(); err != nil {
		return fmt.Errorf("rex config check rejected the new init.lua, left unchanged:\n%s", strings.TrimSpace(string(out)))
	}
	if err := writeAtomic(cfgPath, []byte(next)); err != nil {
		return err
	}
	fmt.Println("wrote " + plugin)
	if found {
		fmt.Println("updated the snippets-view block in " + cfgPath)
	} else {
		fmt.Println("added a snippets-view block to " + cfgPath)
	}
	if key != "" {
		fmt.Printf("action \"snippets\" (palette: Snippets: Toggle View), key %s\n", key)
	}
	return rexReload(reload)
}

func rexUninstall(reload bool) error {
	cfgPath := rexConfigPath()
	old, err := os.ReadFile(cfgPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	next, found := withRexBlock(string(old), "")
	if found {
		if err := writeAtomic(cfgPath, []byte(next)); err != nil {
			return err
		}
		fmt.Println("removed the snippets-view block from " + cfgPath)
	} else {
		fmt.Println(cfgPath + " has no snippets-view block")
	}
	dir := filepath.Dir(rexPluginPath())
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	fmt.Println("removed " + dir)
	if !found {
		return nil
	}
	return rexReload(reload)
}

func rexReload(reload bool) error {
	if !reload {
		fmt.Println("run `rex config reload` to load it")
		return nil
	}
	if out, err := exec.Command(rexBin(), "config", "reload").CombinedOutput(); err != nil {
		return fmt.Errorf("rex config reload: %s", firstNonEmpty(strings.TrimSpace(string(out)), err.Error()))
	}
	fmt.Println("reloaded Rex's config")
	return nil
}

// ---- Tern -----------------------------------------------------------------------

func ternInstall() error {
	dir, err := os.MkdirTemp("", "snippets-view-tern-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	for _, name := range []string{"plugin.toml", "window.luau"} {
		raw, err := plugins.FS.ReadFile("tern/" + name)
		if err != nil {
			return err
		}
		if name == "window.luau" {
			// A Luau string literal is quoted like a Lua one.
			raw = []byte(strings.Replace(string(raw), `"@BIN@"`, luaString(selfPath()), 1))
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
			return err
		}
	}
	out, err := ternRun("plugin", "install", dir, "--force")
	if err != nil {
		return fmt.Errorf("tern plugin install: %w", err)
	}
	fmt.Print(string(out))
	fmt.Printf("command \"Snippets\" in Tern's palette, key %s\n", ternKey)
	return nil
}

func ternUninstall() error {
	out, err := ternRun("plugin", "remove", ternPluginID)
	if err != nil {
		return fmt.Errorf("tern plugin remove: %w", err)
	}
	fmt.Print(string(out))
	return nil
}
