package document

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

type Access interface {
	Read(
		ctx context.Context,
		target documentview.Ref,
		transport documentview.Transport,
	) (
		doc documentview.Document,
		err error,
	)
	Write(
		ctx context.Context,
		target documentview.Ref,
		change documentview.Change,
		transport documentview.Transport,
	) (
		written documentview.Revision,
		err error,
	)
	Host(
		path string,
		transport documentview.Transport,
	) (
		ref documentview.Ref,
		err error,
	)
	Admit(
		ctx context.Context,
		path string,
	) error
}
