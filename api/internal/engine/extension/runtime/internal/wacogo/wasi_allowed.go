package wacogo

import (
	"strings"

	"github.com/partite-ai/wacogo/wasi/cli/environment"
	"github.com/partite-ai/wacogo/wasi/cli/exit"
	"github.com/partite-ai/wacogo/wasi/cli/stderr"
	"github.com/partite-ai/wacogo/wasi/cli/stdin"
	"github.com/partite-ai/wacogo/wasi/cli/stdout"
	"github.com/partite-ai/wacogo/wasi/cli/terminalinput"
	"github.com/partite-ai/wacogo/wasi/cli/terminaloutput"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstderr"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstdin"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstdout"
	"github.com/partite-ai/wacogo/wasi/clocks/monotonicclock"
	"github.com/partite-ai/wacogo/wasi/filesystem/preopens"
	filesystem "github.com/partite-ai/wacogo/wasi/filesystem/types"
	"github.com/partite-ai/wacogo/wasi/io/poll"
	"github.com/partite-ai/wacogo/wasi/io/streams"
	"github.com/partite-ai/wacogo/wasi/io/wioerror"
)

const versionSeparator = "@"

func versionedWASIImports() (names []string) {
	return []string{
		wioerror.InterfaceName,
		poll.InterfaceName,
		streams.InterfaceName,
		environment.InterfaceName,
		exit.InterfaceName,
		stdin.InterfaceName,
		stdout.InterfaceName,
		stderr.InterfaceName,
		terminalinput.InterfaceName,
		terminaloutput.InterfaceName,
		terminalstdin.InterfaceName,
		terminalstdout.InterfaceName,
		terminalstderr.InterfaceName,
		filesystem.InterfaceName,
		preopens.InterfaceName,
		monotonicclock.InterfaceName,
	}
}

func AllowedWASIImports() (names []string) {
	for _, name := range versionedWASIImports() {
		unversioned, _, _ := strings.Cut(name, versionSeparator)
		names = append(names, unversioned)
	}
	return names
}
