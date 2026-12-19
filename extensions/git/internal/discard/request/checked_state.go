package request

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	RetryKind   = "discard"
	CheckedJSON = `{"kind":"discard","checked":true}`
)

type checkedState struct {
	Kind    string `json:"kind"`
	Checked bool   `json:"checked"`
}

func isChecked(raw string) bool {
	var state checkedState
	if err := guest.DecodeJSON([]byte(raw), &state); err != nil {
		return false
	}
	return state.Kind == RetryKind && state.Checked
}
