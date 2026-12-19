package document

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

type Contents interface {
	ReadContent(
		root string,
		path string,
	) (
		content workbench.Content,
		err error,
	)
	WriteContent(
		root string,
		path string,
		text string,
		encoding string,
	) error
}
