package icon

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrIconNotOffered = problem.New(problem.Conflict, "folder: the owner of this row declares no icon")
	ErrIconChoice     = problem.New(problem.InvalidArgument, "folder: choose exactly one of icon, image and source")
)
