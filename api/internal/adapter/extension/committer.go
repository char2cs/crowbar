package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
)

type Committer interface {
	Check(
		key string,
		data []byte,
	) error

	Commit(
		ctx context.Context,
		owner extension.ID,
		changes changeset.Changes,
		transaction func(write func(native any) error) error,
	) error
}
