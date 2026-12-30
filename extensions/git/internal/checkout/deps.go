package checkout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
)

type Deps struct {
	Finder    locate.Finder
	Git       cli.Runner
	Defaults  port.Defaults
	Worktrees port.Adder
	Keeper    port.Dropper
	Book      note.Book
	Allocator port.Allocator
	Rows      port.Rows
	Open      port.Opener
}
