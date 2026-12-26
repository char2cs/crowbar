package safepath

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrPathEscapesWorkspace = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "path escapes the workspace"))

var ErrNotAbsolute = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "path is not absolute"))

var ErrDanglingSymlink = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "symlink target does not exist"))

var ErrFileTooLarge = fmt.Errorf("%w", problem.New(problem.TooLarge, "file too large"))

var ErrDocumentChanged = fmt.Errorf("%w", problem.New(problem.DocumentChanged, "the document changed on disk"))
