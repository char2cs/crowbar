//go:build tinygo

package main

import (
	"fmt"
	"os"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/export"
	"github.com/char2cs/crowbar/extensions/git/internal/host/importset"
)

var _ = export.Bind(guest.NewRouter(routes()))

func routes() guest.Routes {
	built, err := app.Build(importset.Real())
	if err != nil {
		fmt.Fprintln(os.Stderr, "git: build routes:", err)
		os.Exit(1)
	}
	return built
}

func main() {}
