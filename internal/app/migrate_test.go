package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const ottySnippet = "[recipe]\nname = \"ping\"\nversion = 1\nscope = \"text_snippet\"\ncontent = \"layout\"\nalias = \"p\"\n\n[snippet]\ntext = \"echo ping\"\n"
const ottyLayout = "[recipe]\nname = \"dev\"\nversion = 1\nscope = \"layout\"\n\n[layout]\nsplit = \"right\"\n"

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// legacyHome is a home folder laid out the way the Otty-era install left it.
func legacyHome(t *testing.T) string {
	t.Helper()
	h := t.TempDir()
	t.Setenv("HOME", h)
	for _, k := range []string{"SNIPPETS_HOME", "SNIPPETS_RECIPES_DIR", "OTTY_RECIPES_DIR"} {
		t.Setenv(k, "")
	}
	old := filepath.Join(h, ".config/otty/views/otty-snippets-view")
	writeFile(t, filepath.Join(old, "groups.json"), `{"version":1,"groups":[{"id":"g1","name":"db"}],"assign":{"A":"g1"}}`)
	writeFile(t, filepath.Join(old, "trash/1-X.ottyrecipe"), "old trash")
	writeFile(t, filepath.Join(old, "otty-snippets-view"), "binary")
	writeFile(t, filepath.Join(h, ".config/otty/recipes/A.ottyrecipe"), ottySnippet)
	writeFile(t, filepath.Join(h, ".config/otty/recipes/L.ottyrecipe"), ottyLayout)
	return h
}

func TestMigrate(t *testing.T) {
	h := legacyHome(t)
	done, err := migrate()
	if err != nil || len(done) != 3 {
		t.Fatalf("done = %q, err = %v", done, err)
	}
	dir := filepath.Join(h, ".config/snippets-view")
	if viewDir() != dir || recipesDir() != filepath.Join(dir, "recipes") {
		t.Fatalf("dirs = %s, %s", viewDir(), recipesDir())
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, "groups.json")); !strings.Contains(string(raw), `"g1"`) {
		t.Fatalf("groups.json = %s", raw)
	}
	if exists(filepath.Join(h, ".config/otty/views/otty-snippets-view/groups.json")) {
		t.Fatal("groups.json must move, not copy")
	}
	if !exists(filepath.Join(dir, "trash/1-X.ottyrecipe")) {
		t.Fatal("trash not moved")
	}
	// Snippets keep their IDs, so groups.json still assigns them; layouts stay Otty's.
	snips := loadSnippets()
	if len(snips) != 1 || snips[0].ID != "A" || loadMeta().groupOf("A") != "g1" {
		t.Fatalf("snippets = %+v", snips)
	}
	if exists(filepath.Join(dir, "recipes/L.ottyrecipe")) {
		t.Fatal("a layout recipe is not a snippet")
	}
	if !exists(filepath.Join(h, ".config/otty/recipes/A.ottyrecipe")) {
		t.Fatal("Otty's own recipe must stay")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".recipes-*")); len(left) != 0 {
		t.Fatalf("temp folder left behind: %v", left)
	}

	// A second run finds every destination in place.
	if done, err := migrate(); err != nil || len(done) != 0 {
		t.Fatalf("second run = %q, %v", done, err)
	}
	// Recipes are copied once: a snippet deleted here doesn't come back.
	os.Remove(filepath.Join(dir, "recipes/A.ottyrecipe"))
	if migrate(); exists(filepath.Join(dir, "recipes/A.ottyrecipe")) {
		t.Fatal("deleted snippet came back")
	}
}

func TestMigrateKeepsNewData(t *testing.T) {
	h := legacyHome(t)
	dir := filepath.Join(h, ".config/snippets-view")
	writeFile(t, filepath.Join(dir, "groups.json"), `{"version":1,"groups":[{"id":"new","name":"new"}]}`)
	writeFile(t, filepath.Join(dir, "trash/1-X.ottyrecipe"), "different")
	writeFile(t, filepath.Join(dir, "recipes/B.ottyrecipe"), ottySnippet)

	done, err := migrate()
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, "groups.json")); !strings.Contains(string(raw), `"new"`) {
		t.Fatalf("existing groups.json overwritten: %s", raw)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, "trash/1-X.ottyrecipe")); string(raw) != "different" {
		t.Fatalf("trash file overwritten: %s", raw)
	}
	old := filepath.Join(h, ".config/otty/views/otty-snippets-view/trash/1-X.ottyrecipe")
	if !exists(old) || len(done) != 1 || !strings.Contains(done[0], "kept 1 trash") {
		t.Fatalf("conflict must stay in the old folder and be reported: %q", done)
	}
	if exists(filepath.Join(dir, "recipes/A.ottyrecipe")) {
		t.Fatal("an existing recipes folder must not be filled from Otty's")
	}
}

func TestMigrateRespectsOverrides(t *testing.T) {
	h := legacyHome(t)
	t.Setenv("SNIPPETS_HOME", filepath.Join(h, "custom"))
	t.Setenv("OTTY_RECIPES_DIR", filepath.Join(h, "custom-recipes"))
	if done, err := migrate(); err != nil || len(done) != 0 {
		t.Fatalf("done = %q, %v", done, err)
	}
	if exists(filepath.Join(h, "custom")) || exists(filepath.Join(h, "custom-recipes")) {
		t.Fatal("override folders must not be touched")
	}
}

func TestDetailsViewOursBothNames(t *testing.T) {
	for _, v := range []string{
		`command="/Users/you/.local/bin/snippets-view --lang en"`,
		`command="/Users/you/.config/otty/views/otty-snippets-view/otty-snippets-view"`,
		`id="snippets" command="/opt/x"`,
	} {
		if !detailsViewOurs(v) {
			t.Errorf("not recognised: %s", v)
		}
	}
	if detailsViewOurs(`id="git"`) {
		t.Error("another view taken as ours")
	}
}
