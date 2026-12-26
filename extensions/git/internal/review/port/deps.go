package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

type Deps struct {
	Reader  record.Reader
	Writer  record.Writer
	Events  Events
	Calls   Calls
	Avatars Avatars
	Clock   Clock
	Minter  Minter
	Files   Files
}
