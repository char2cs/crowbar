package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

type Contents interface {
	ReadContent(
		root string,
		path string,
	) (
		content file.Content,
		err error,
	)
	WriteContent(
		ctx context.Context,
		root string,
		path string,
		change file.Replacement,
	) (
		version string,
		err error,
	)
}
