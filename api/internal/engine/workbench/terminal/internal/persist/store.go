package persist

import (
	"context"

	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/session"
)

type Store interface {
	Save(
		ctx context.Context,
		session sessionrow.Row,
	) error
	Delete(
		ctx context.Context,
		id string,
	) error
	List(
		ctx context.Context,
	) (
		[]sessionrow.Row,
		error,
	)
}
