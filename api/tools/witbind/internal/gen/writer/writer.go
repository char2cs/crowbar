package writer

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
)

type Writer struct {
	buf   strings.Builder
	local bool
}

func NewLocal() *Writer {
	return &Writer{local: true}
}

func (w *Writer) Emitf(
	format string,
	args ...any,
) {
	fmt.Fprintf(&w.buf, format, args...)
}

func (w *Writer) Raw(text string) {
	w.buf.WriteString(text)
}

func (w *Writer) Function(
	signature string,
	e *collect.Entry,
	body string,
) {
	w.Emitf(signature, e.Key, e.Go, w.qualifier())
	w.Raw(body)
	w.Raw(genFuncEnd)
}

func (w *Writer) qualifier() string {
	if w.local {
		return ""
	}
	return typing.AbiPackage + "."
}

func (w *Writer) String() string {
	return w.buf.String()
}
