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
		text string,
		encoding string,
		base string,
	) (
		version string,
		err error,
	)
}
