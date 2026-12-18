package install

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var ErrPathNotAbsolute = problem.New(problem.InvalidArgument, "extension package path must be absolute")
