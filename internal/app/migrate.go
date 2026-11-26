package app

// Moving data out of Otty's folders.
//
// Before the rename to snippets-view, groups.json and trash/ lived next to the
// binary in ~/.config/otty/views/otty-snippets-view, and the snippets were
// Otty's own ~/.config/otty/recipes. Now everything is under
// ~/.config/snippets-view. migrate runs at every start and does each step only
// while its destination is missing, so running it again changes nothing.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

func legacyViewDir() string    { return filepath.Join(home(), ".config/otty/views/otty-snippets-view") }
func legacyRecipesDir() string { return filepath.Join(home(), ".config/otty/recipes") }

// migrate moves groups.json and trash/ from the old view folder and copies
// Otty's text snippets once into recipes/. A folder given through an
// environment variable is the user's choice and is left alone. It returns one
// line per step it took.
func migrate() ([]string, error) {
	var done []string
	if os.Getenv("SNIPPETS_HOME") == "" {
		d, err := migrateViewData(legacyViewDir(), viewDir())
		done = append(done, d...)
		if err != nil {
			return done, err
		}
	}
	if os.Getenv("SNIPPETS_RECIPES_DIR") == "" && os.Getenv("OTTY_RECIPES_DIR") == "" {
		d, err := copyOttyRecipes(legacyRecipesDir(), recipesDir())
		done = append(done, d...)
		if err != nil {
			return done, err
		}
	}
	return done, nil
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

// migrateViewData moves groups.json unless the new folder has one, and every
// trash file the new trash/ lacks. A trash file present in both with different
// content stays in the old folder and is reported.
func migrateViewData(from, to string) ([]string, error) {
	var done []string
	if exists(filepath.Join(from, "groups.json")) && !exists(filepath.Join(to, "groups.json")) {
		if err := os.MkdirAll(to, 0o755); err != nil {
			return done, err
		}
		if err := os.Rename(filepath.Join(from, "groups.json"), filepath.Join(to, "groups.json")); err != nil {
			return done, err
		}
		done = append(done, fmt.Sprintf("moved groups.json to %s", to))
	}
	oldTrash, newTrash := filepath.Join(from, "trash"), filepath.Join(to, "trash")
	entries, err := os.ReadDir(oldTrash)
	if err != nil {
		return done, nil // no old trash
	}
	if err := os.MkdirAll(newTrash, 0o755); err != nil {
		return done, err
	}
	moved, kept := 0, 0
	for _, e := range entries {
		src, dst := filepath.Join(oldTrash, e.Name()), filepath.Join(newTrash, e.Name())
		if !exists(dst) {
			if err := os.Rename(src, dst); err != nil {
				return done, err
			}
			moved++
			continue
		}
		a, errA := os.ReadFile(src)
		b, errB := os.ReadFile(dst)
		if errA == nil && errB == nil && bytes.Equal(a, b) {
			_ = os.Remove(src)
			continue
		}
		kept++
	}
	if moved > 0 {
		done = append(done, fmt.Sprintf("moved %d trash files to %s", moved, newTrash))
	}
	if kept > 0 {
		done = append(done, fmt.Sprintf("kept %d trash files in %s: a different file of the same name is already in %s", kept, oldTrash, newTrash))
	} else {
		_ = os.Remove(oldTrash) // only removes it when empty
	}
	return done, nil
}

// copyOttyRecipes copies Otty's text-snippet recipes into a recipes folder
// that doesn't exist yet. Other recipe kinds stay Otty's alone. The files keep
// their names, which are the snippet IDs groups.json refers to. The copy is
// built beside the target and renamed into place, so a failed run leaves no
// half-filled folder that would stop the next one.
func copyOttyRecipes(from, to string) ([]string, error) {
	if exists(to) {
		return nil, nil
	}
	paths, _ := filepath.Glob(filepath.Join(from, "*"+recipeExt))
	var snips []string
	for _, p := range paths {
		if _, ok := parseSnippet(p); ok {
			snips = append(snips, p)
		}
	}
	if len(snips) == 0 {
		return nil, nil
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(to), ".recipes-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp) // empty after the rename
	for _, p := range snips {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(tmp, filepath.Base(p)), raw, 0o644); err != nil {
			return nil, err
		}
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, to); err != nil {
		return nil, err
	}
	return []string{fmt.Sprintf("copied %d snippets from %s to %s", len(snips), from, to)}, nil
}

// runMigrate is the migrate subcommand install.sh calls before it retires the
// old folder.
func runMigrate() error {
	done, err := migrate()
	for _, d := range done {
		fmt.Println(d)
	}
	if err == nil && len(done) == 0 {
		fmt.Println("nothing to migrate")
	}
	return err
}
