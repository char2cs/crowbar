package structure

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/listing"
	namingport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/naming/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation"
	obligationport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/reading"
	relocationport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/port"
	removalport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space/operation"
	spaceport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/subtree"
)

const SpaceDeleteKind = space.DeleteKind

type (
	CreateRequest     = request.Create
	MoveFolderRequest = request.MoveFolder
	MoveThreadRequest = request.MoveThread

	ReadFileWrite = listing.FileWrite
	ReadFolder    = listing.Folder
	ReadOffsets   = listing.Offsets
	ReadSnapshot  = listing.Snapshot
	ReadThread    = listing.Thread

	CreateExtensions = creation.Extensions
	DeleteThreads    = removalport.DeleteThreads
	DueExtensions    = obligationport.DueExtensions
	DueMoves         = obligation.Moves
	MoveExtensions   = relocationport.MoveExtensions
	ReadExtensions   = reading.Extensions
	ReadThreads      = reading.Threads
	ReadWork         = reading.Work
	SubtreeRemover   = subtree.Remover
	RenameExtensions = namingport.RenameExtensions
	RetryExtensions  = retrial.Extensions
	SpaceExtensions  = spaceport.SpaceExtensions
	SpaceRecords     = operation.SpaceRecords
	SpaceSettler     = operation.SpaceSettler
	SpaceStarter     = operation.SpaceStarter
	SpaceThreads     = spaceport.SpaceThreads
	ThreadDeleter    = removalport.ThreadDeleter
)
