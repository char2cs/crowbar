package action

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
)

const (
	whenSpace     = "space"
	whenThread    = "thread"
	whenFolder    = "folder"
	whenOwnThread = "own-thread"

	reasonNoModalOpens = "a command never opens a modal"
)

type Command struct {
	ID         string          `yaml:"id"`
	Title      string          `yaml:"title"`
	Icon       string          `yaml:"icon"`
	When       visibility.List `yaml:"when"`
	Keybinding string          `yaml:"keybinding"`
	Opens      *open.Targets   `yaml:"opens"`
}

func CheckCommands(
	listing check.Listing,
	commands []Command,
	pages open.Pages,
) error {
	key := refuse.Member(refuse.KeyContrib, "commands")
	for index, command := range commands {
		if err := validateCommand(listing, pages, refuse.Element(key, index), command); err != nil {
			return err
		}
	}
	return nil
}

func validateCommand(
	listing check.Listing,
	pages open.Pages,
	key string,
	command Command,
) error {
	if !check.IsToken(command.ID) {
		return refuse.Reject(refuse.Member(key, "id"), refuse.ReasonToken)
	}
	if err := refuse.Fields(refuse.Required{Key: refuse.Member(key, "title"), Value: command.Title}); err != nil {
		return err
	}
	err := visibility.Check(refuse.Member(key, "when"), command.When, whenSpace, whenThread, whenFolder, whenOwnThread)
	if err != nil {
		return err
	}
	if err = check.RequireIcon(listing, refuse.Member(key, "icon"), command.Icon); err != nil {
		return err
	}
	if command.Opens == nil {
		return nil
	}
	if command.Opens.Modal != "" {
		return refuse.Reject(refuse.Member(refuse.Member(key, "opens"), "modal"), reasonNoModalOpens)
	}
	return open.Check(pages, refuse.Member(key, "opens"), command.Opens)
}
