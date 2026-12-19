package report

import (
	"io"
)

type printer struct {
	w   io.Writer
	err error
}
