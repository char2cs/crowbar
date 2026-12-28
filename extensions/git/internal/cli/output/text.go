package output

import "strings"

type Text struct {
	limit int
	text  strings.Builder
}

func NewText(limit int) *Text {
	return &Text{limit: limit}
}

func (t *Text) Write(data []byte) (
	taken int,
	err error,
) {
	if t.text.Len()+len(data) > t.limit {
		return 0, ErrTooLarge
	}
	return t.text.Write(data)
}

func (t *Text) String() string {
	return t.text.String()
}
