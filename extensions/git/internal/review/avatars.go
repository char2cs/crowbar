package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/port"
)

type (
	Avatars = port.Avatars
)

const (
	SideLeft       = discussion.SideLeft
	SideRight      = discussion.SideRight
	StatusOpen     = discussion.StatusOpen
	StatusResolved = discussion.StatusResolved
)
