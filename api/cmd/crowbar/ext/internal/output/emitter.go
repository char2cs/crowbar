package output

import "io"

type Emitter struct {
	Record func(out io.Writer, row map[string]string) error
	Table  func(out io.Writer, rows []map[string]string) error
}
