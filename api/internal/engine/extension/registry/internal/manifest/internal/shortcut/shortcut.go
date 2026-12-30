package shortcut

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
)

const (
	whenThread    = "thread"
	whenFolder    = "folder"
	whenOwnThread = "own-thread"
)

func Check(
	commands []string,
	shortcuts []Declaration,
) error {
	key := refuse.Member(refuse.KeyContrib, "shortcuts")
	shown := slices.Concat(commands, open.HostCommands())
	for index, declared := range shortcuts {
		if err := validate(shown, refuse.Element(key, index), declared); err != nil {
			return err
		}
	}
	return nil
}

func validate(
	shown []string,
	key string,
	declared Declaration,
) error {
	err := visibility.Check(refuse.Member(key, "when"), declared.When, whenThread, whenFolder, whenOwnThread)
	if err != nil {
		return err
	}
	show := refuse.Member(key, "show")
	if len(declared.Show) == 0 {
		return refuse.Missing(show)
	}
	return refuse.Names(show, declared.Show, shown...)
}
