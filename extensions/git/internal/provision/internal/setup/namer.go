package setup

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
)

const (
	maxNameAttempts = 20
	namePrefix      = "chat-"
)

type Namer interface {
	BranchFor(
		repo string,
		requested string,
	) (
		branch string,
		err error,
	)
}

func NewNamer(
	git port.Git,
	names port.Names,
) Namer {
	return &generator{git: git, names: names}
}

func collides(
	taken []string,
	candidate string,
) bool {
	return slices.ContainsFunc(taken, func(name string) bool {
		return name == candidate || strings.HasSuffix(name, "/"+candidate)
	})
}

func HintOf(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}
