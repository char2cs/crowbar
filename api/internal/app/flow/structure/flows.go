package structure

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/naming"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/ordering"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/reading"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space"
)

type Flows struct {
	Read   reading.Read
	Create creation.Creator
	Rename naming.Renamer
	Move   relocation.Mover
	Order  ordering.Orderer
	Delete removal.Deleter
	Space  space.Remover
	Due    obligation.Follower
	Retry  retrial.FolderRetry
}
