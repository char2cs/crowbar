package command

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrFolderMissing     = problem.New(problem.NotFound, "no such folder")
	ErrNotOwner          = problem.New(problem.Forbidden, "only the owner of a folder changes it")
	ErrIgnoreNeedsPath   = problem.New(problem.Forbidden, "ignore patterns apply only to a folder at a path its owner allocated or may reach")
	ErrIgnoreTooManyList = problem.New(problem.InvalidArgument, "an ignore list holds at most 1000 patterns")
	ErrIgnoreTooLong     = problem.New(problem.InvalidArgument, "an ignore pattern is at most 1 KiB")
	ErrIgnoreTooLarge    = problem.New(problem.InvalidArgument, "an ignore list is at most 64 KiB in all")
)
