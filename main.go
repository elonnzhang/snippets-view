// Command snippets-view lists text snippets (Otty-format recipes in
// ~/.config/snippets-view/recipes), organised into groups kept in groups.json,
// and types the chosen one into a terminal pane. It runs in Otty's details
// panel, as a Herdr plugin pane, or as a pane in Rex or Tern.
//
// The view itself lives in internal/app; this file only starts it.
package main

import (
	"fmt"
	"os"

	"github.com/elonnzhang/snippets-view/internal/app"
	_ "github.com/elonnzhang/snippets-view/internal/noquery" // must stay: see the package comment
)

func main() {
	if err := app.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "snippets-view:", err)
		os.Exit(1)
	}
}
