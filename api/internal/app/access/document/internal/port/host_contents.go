package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

type HostContents interface {
	ReadHostContent(
		absPath string,
	) (
		content file.Content,
		err error,
	)
	WriteHostContent(
		ctx context.Context,
		absPath string,
		change file.Replacement,
	) (
		version string,
		err error,
	)
}
