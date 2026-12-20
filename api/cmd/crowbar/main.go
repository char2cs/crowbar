package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/char2cs/crowbar/api/cmd/crowbar/serve"

	"github.com/char2cs/crowbar/api/cmd/crowbar/descriptor"
	"github.com/char2cs/crowbar/api/cmd/crowbar/ext"
	"github.com/char2cs/crowbar/api/cmd/crowbar/pair"
	"github.com/char2cs/crowbar/api/cmd/crowbar/paths"
	"github.com/char2cs/crowbar/api/cmd/crowbar/relay"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal/core/metadata"
)

func newRootCmd() (
	root *cobra.Command,
) {
	root = &cobra.Command{
		Use:   "crowbar",
		Short: "Crowbar — self-improving agentic development platform",
	}
	root.AddCommand(serve.Command(embeddedStaticFS), newVersionCmd(), newHandoffCmd(), relay.Command(), descriptor.Command(), paths.Command(), newMigrateCmd(), pair.Command(), ext.Command())
	return root
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		RunE: func(
			_ *cobra.Command,
			_ []string,
		) error {
			meta, err := metadata.Load()
			if err != nil {
				return fmt.Errorf("version: %w", err)
			}
			fmt.Println("crowbar " + meta.Version.Number)
			return nil
		},
	}
}

func embeddedStaticFS() (
	staticFS fs.FS,
	err error,
) {
	web := embeddedWeb()
	if _, err = web.Open("."); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("embedded web assets: %w", err)
	}
	staticFS, err = fs.Sub(web, "web/dist")
	if err != nil {
		return nil, fmt.Errorf("embedded web assets: %w", err)
	}
	return staticFS, nil
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(ext.ExitCode(err))
	}
}
