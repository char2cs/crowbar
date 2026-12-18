package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/render"
)

type (
	Avatars       = port.Avatars
	Calls         = port.Calls
	Clock         = port.Clock
	Comment       = discussion.Comment
	ConflictError = fault.ConflictError
	Deps          = port.Deps
	Entry         = record.Entry
	Events        = port.Events
	Message       = discussion.Message
	PostInput     = discussion.PostInput
	Reader        = record.Reader
	Side          = discussion.Side
	Thread        = discussion.Thread
	ToolResult    = render.ToolResult
	Writer        = record.Writer
)

const (
	SideLeft       = discussion.SideLeft
	SideRight      = discussion.SideRight
	StatusOpen     = discussion.StatusOpen
	StatusResolved = discussion.StatusResolved
)
