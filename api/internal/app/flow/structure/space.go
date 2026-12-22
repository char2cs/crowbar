package structure

import "context"

type Space struct {
	starter SpaceStarter
	settler SpaceSettler
	intents SpaceIntents
	folders SpaceFolders
	threads SpaceThreads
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
	extensions SpaceExtensions
	records    SpaceRecords
}

func NewSpace(
	starter SpaceStarter,
	settler SpaceSettler,
	intents SpaceIntents,
	folders SpaceFolders,
	threads SpaceThreads,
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
	extensions SpaceExtensions,
	records SpaceRecords,
) *Space {
	return &Space{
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
