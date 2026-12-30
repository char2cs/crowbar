package command

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
)

const (
	reasonNoModalOpens = "a command never opens a modal"
	whenSpace          = "space"
	whenThread         = "thread"
	whenFolder         = "folder"
	whenOwnThread      = "own-thread"
)

func Check(
	commands []Declaration,
	targets open.Targets,
) error {
	key := check.Member(check.KeyContrib, "commands")
	for index, command := range commands {
		if err := checkCommand(targets, check.Element(key, index), command); err != nil {
			return err
		}
	}
	return nil
}

func checkCommand(
	targets open.Targets,
	key string,
	command Declaration,
) error {
	if err := check.Token(check.Member(key, "id"), command.ID); err != nil {
		return err
	}
	if err := check.Fields(check.Field{Key: check.Member(key, "title"), Value: command.Title}); err != nil {
		return err
	}
	at := check.Member(key, "when")
	if err := check.Places(at, command.When, whenSpace, whenThread, whenFolder, whenOwnThread); err != nil {
		return err
	}
	if command.Opens == nil {
		return nil
	}
	if command.Opens.Modal != "" {
		return check.Reject(check.Member(check.Member(key, "opens"), "modal"), reasonNoModalOpens)
	}
	return open.Check(targets, check.Member(key, "opens"), command.Opens)
}
