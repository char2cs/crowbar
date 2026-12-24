package port

import (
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
		root string,
		path string,
		text string,
		encoding string,
		base string,
	) (
		version string,
		err error,
	)
}
