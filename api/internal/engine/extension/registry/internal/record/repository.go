package record

import (
	"context"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Repository interface {
	Find(
		ctx context.Context,
		id domainextension.ID,
	) (
		found *Entry,
		err error,
	)

	List(
		ctx context.Context,
	) (
		listed []*Entry,
		err error,
	)

	Decide(
		ctx context.Context,
		offered Candidate,
	) (
		outcome Outcome,
		err error,
	)

	Put(
		ctx context.Context,
		next Entry,
	) error

	Change(
		ctx context.Context,
		id domainextension.ID,
		mutate func(*Entry) error,
	) error

	ChangeWith(
		ctx context.Context,
		id domainextension.ID,
		mutate func(*Entry) error,
		alongside func(native any) error,
	) error

	Migrate(
		ctx context.Context,
		id domainextension.ID,
		storageVersion int,
		write func(native any) error,
	) error

	Remove(
		ctx context.Context,
		id domainextension.ID,
	) error

	IdentifyAll(
		ctx context.Context,
	) error

	Fail(
		ctx context.Context,
		id domainextension.ID,
		reason string,
	) error
}
