package document

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

type HostContents interface {
	ReadHostContent(
		absPath string,
	) (
		content workbench.Content,
		err error,
	)
	WriteHostContent(
		absPath string,
		text string,
		encoding string,
	) error
}
