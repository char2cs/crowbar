package view

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
)

type Notice struct {
	Text   string
	Tone   string
	Action *string
	TurnID *string
	Params []pair.Pair
}
