package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
)

type (
	Deps          = setup.Deps
	Allocator     = port.Allocator
	Git           = port.Git
	Logger        = port.Logger
	Names         = port.Names
	Operation     = port.Operation
	Importer      = intake.Importer
	ImportRequest = intake.ImportRequest
)
