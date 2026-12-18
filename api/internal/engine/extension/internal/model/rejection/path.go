package rejection

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrCrossRoot = problem.New(problem.InvalidArgument, "paths are in different roots")

var ErrPathDenied = problem.New(problem.Forbidden, "path is on the deny-list")

var ErrPathNotAbsolute = problem.New(problem.InvalidArgument, "path is not absolute")

var ErrPathOutsideRoots = problem.New(problem.Forbidden, "path is outside the allowed roots")

var ErrRootItself = problem.New(problem.InvalidArgument, "the root itself cannot be removed")

var ErrRootRefused = problem.New(problem.Forbidden, "root is the filesystem root, the home directory or an ancestor of it")

var ErrWorkdirNotAbsolute = problem.New(problem.InvalidArgument, "working directory is not absolute")

var ErrWorkdirOutsideRoots = problem.New(problem.Forbidden, "working directory is outside the allowed roots")
