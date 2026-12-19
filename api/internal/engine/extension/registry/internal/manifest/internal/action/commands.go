package action

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	WhenSpace  = "space"
	whenThread = "thread"
	whenFolder = "folder"
)

func CheckCommands(parsed document.Manifest) error {
	key := refuse.Member(refuse.KeyContrib, "commands")
	for index, command := range parsed.Contributes.Commands {
		if err := validateCommand(parsed, refuse.Element(key, index), command); err != nil {
			return err
		}
	}
	return nil
}

func validateCommand(
	parsed document.Manifest,
	key string,
	command document.Command,
) error {
	if !charset.IsToken(command.ID) {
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
	return validateOpens(parsed, refuse.Member(key, "opens"), command.Opens)
}
