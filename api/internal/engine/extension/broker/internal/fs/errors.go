package fs

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var ErrNotAbsolute = problem.New(problem.InvalidArgument, "path is not absolute")

var ErrOutsideRoots = problem.New(problem.Forbidden, "path is outside the allowed roots")

var ErrRootRefused = problem.New(problem.Forbidden, "root is the filesystem root, the home directory or an ancestor of it")

var ErrDenied = problem.New(problem.Forbidden, "path is on the deny-list")

var ErrCrossRoot = problem.New(problem.InvalidArgument, "paths are in different roots")

var ErrRootItself = problem.New(problem.InvalidArgument, "the root itself cannot be removed")

var ErrInvalidRange = problem.New(problem.InvalidArgument, "offset or length is negative")

var ErrReadTooLarge = problem.New(problem.TooLarge, "read length exceeds the limit")

var ErrInvalidDepth = problem.New(problem.InvalidArgument, "unknown removal depth")
