package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space/operation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space/port"
)

type space struct {
	starter operation.SpaceStarter
	settler operation.SpaceSettler
	intents operation.SpaceIntents
	folders port.SpaceFolders
	threads port.SpaceThreads
	closer  interface {
		Stop(
			ctx context.Context,
			id string,
		) error
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	}
	extensions port.SpaceExtensions
	records    operation.SpaceRecords
}

func New(
	starter operation.SpaceStarter,
	settler operation.SpaceSettler,
	intents operation.SpaceIntents,
	folders port.SpaceFolders,
	threads port.SpaceThreads,
	closer interface {
		Stop(
			ctx context.Context,
			id string,
		) error
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	},
	extensions port.SpaceExtensions,
	records operation.SpaceRecords,
) Remover {
	return &space{
		starter:    starter,
		settler:    settler,
		intents:    intents,
		folders:    folders,
		threads:    threads,
		closer:     closer,
		extensions: extensions,
		records:    records,
	}
}
