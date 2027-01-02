package extension

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Threads interface {
	Get(
		ctx context.Context,
		id domainthread.ID,
	) (
		threadview.Info,
		error,
	)
	InSpace(
		ctx context.Context,
		space string,
	) (
		infos []threadview.Info,
		err error,
	)
	List(
		ctx context.Context,
		owner extension.ID,
		space string,
		key folder.Key,
	) (
		infos []threadview.Info,
		err error,
	)
	Create(
		ctx context.Context,
		owner extension.ID,
		spec threadview.Spec,
	) (
		domainthread.ID,
		error,
	)
	Post(
		ctx context.Context,
		id domainthread.ID,
		text string,
	) error
	Move(
		ctx context.Context,
		owner extension.ID,
		id domainthread.ID,
		key folder.Key,
		prepare string,
		prepareValues json.RawMessage,
	) error
	Delete(
		ctx context.Context,
		id domainthread.ID,
	) (
		taken []string,
		err error,
	)
}
