package record

import (
	"context"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Repository struct {
	Finding interface {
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
	}
	Writing interface {
		Put(
			ctx context.Context,
			next Entry,
		) error

		Change(
			ctx context.Context,
			id domainextension.ID,
			mutate func(*Entry) error,
		) error

		Remove(
			ctx context.Context,
			id domainextension.ID,
		) error
	}
	Marking interface {
		IdentifyAll(
			ctx context.Context,
		) error

		Fail(
			ctx context.Context,
			id domainextension.ID,
			reason string,
		) error
	}
}
