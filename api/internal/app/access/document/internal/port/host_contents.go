package port

import (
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
		absPath string,
		change file.Replacement,
	) (
		version string,
		err error,
	)
}
