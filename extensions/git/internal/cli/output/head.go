package output

import "strings"

type Head struct {
	limit int
	text  strings.Builder
}

func NewHead(limit int) *Head {
	return &Head{limit: limit}
}

func (h *Head) Write(data []byte) (
	taken int,
	err error,
) {
	room := h.limit - h.text.Len()
	h.text.Write(data[:min(len(data), room)])
	return len(data), nil
}

func (h *Head) String() string {
	return h.text.String()
}
