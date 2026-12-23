//go:build wasip1 || wasip2

package main

//go:generate make bindings

import (
	"fmt"
	"os"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/export"
)

var _ = export.Bind(guest.NewRouter(routes()), handover.Free)

func routes() guest.Routes {
	built, err := app.Build(realImports())
	if err != nil {
		fmt.Fprintln(os.Stderr, "git: build routes:", err)
		os.Exit(1)
	}
	return built
}

func main() {}
