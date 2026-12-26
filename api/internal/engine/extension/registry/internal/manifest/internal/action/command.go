package action

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	WhenSpace  = "space"
	whenThread = "thread"
	whenFolder = "folder"

	reasonNoModalOpens = "a command never opens a modal"
)

type Command struct {
	ID         string        `yaml:"id"`
	Title      string        `yaml:"title"`
	When       string        `yaml:"when"`
	Keybinding string        `yaml:"keybinding"`
	Opens      *open.Targets `yaml:"opens"`
}

func CheckCommands(
	commands []Command,
	pages open.Pages,
) error {
	key := refuse.Member(refuse.KeyContrib, "commands")
	for index, command := range commands {
		if err := validateCommand(pages, refuse.Element(key, index), command); err != nil {
			return err
		}
	}
	return nil
}

func validateCommand(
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
	if err := refuse.OneOf(refuse.Member(key, "when"), command.When, WhenSpace, whenThread, whenFolder); err != nil {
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
