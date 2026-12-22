package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Newthread struct {
	threads CreateThreads
	opener  interface {
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Start(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
	starter    CreateStarter
	settler    CreateSettler
	folders    CreateFolders
	extensions CreateExtensions
	failer     CreateFailer
}

func New(
	threads CreateThreads,
	opener interface {
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Start(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	},
	starter CreateStarter,
	settler CreateSettler,
	folders CreateFolders,
	extensions CreateExtensions,
	failer CreateFailer,
) *Newthread {
	return &Newthread{
		threads:    threads,
		opener:     opener,
		starter:    starter,
		settler:    settler,
		folders:    folders,
		extensions: extensions,
		failer:     failer,
	}
}
