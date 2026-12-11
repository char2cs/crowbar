package folder

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrIconNotOffered = problem.New(problem.Conflict, "folder: the owner of this row declares no icon")
	ErrSpaceRequired  = problem.New(problem.InvalidArgument, "folder: space is required")
	ErrIDRequired     = problem.New(problem.InvalidArgument, "folder: id is required")
	ErrLabelRequired  = problem.New(problem.InvalidArgument, "folder: label is required")
	ErrIndexInvalid   = problem.New(problem.InvalidArgument, "folder: index must not be negative")
	ErrIconChoice     = problem.New(problem.InvalidArgument, "folder: choose exactly one of icon, image and source")
)
