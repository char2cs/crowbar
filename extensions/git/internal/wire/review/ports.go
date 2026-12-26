package review

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/review/port"
	record "github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

type Ports struct {
	Reader  record.Reader
	Writer  record.Writer
	Events  port.Events
	Calls   port.Calls
	Avatars port.Avatars
	Clock   port.Clock
	Names   Names
	Files   port.Files
}
