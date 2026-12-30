package ext

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/cmd/crowbar/client"
	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/output"
	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/transport"
	"github.com/char2cs/crowbar/api/internal/core/gateway"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
)

type session struct {
	transport transport.Transport
	local     local.Local
	out       io.Writer
	warn      io.Writer
	emit      output.Emitter
}

func newSession(
	cmd *cobra.Command,
) (
	deps session,
	err error,
) {
	socket, err := gateway.SocketPath("unix://")
	if err != nil {
		return session{}, err
	}
	resolved, err := home.Resolve()
	if err != nil {
		return session{}, fmt.Errorf("ext: %w", err)
	}
	asJSON, err := cmd.Flags().GetBool(flagJSON)
	if err != nil {
		return session{}, usage(err)
	}
	carried, err := extension.Bundled()
	if err != nil {
		return session{}, fmt.Errorf("ext: %w", err)
	}
	installed := local.New(resolved.Extensions(), filepath.Join(resolved.Store(), extensionDatabase), carried)
	deps = session{
		transport: transport.New(socket, client.Timeout),
		local:     installed,
		out:       cmd.OutOrStdout(),
		warn:      cmd.ErrOrStderr(),
		emit:      output.Text(installed),
	}
	if asJSON {
		deps.emit = output.JSON()
	}
	return deps, nil
}

func (s session) report(
	id string,
	version string,
	state string,
) error {
	return s.emit.Record(s.out, output.Summary(id, version, state))
}
