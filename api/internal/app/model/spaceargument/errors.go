package spaceargument

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrIDEmpty   = problem.New(problem.InvalidArgument, "space id is empty")
	ErrNameEmpty = problem.New(problem.InvalidArgument, "space name is empty")

	ErrThemeTooLarge  = problem.New(problem.InvalidArgument, "this theme is too large to keep")
	ErrThemeMalformed = problem.New(problem.InvalidArgument, "this theme is damaged and cannot be read")
)
