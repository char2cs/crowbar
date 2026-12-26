package request

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

const (
	RetryKind   = "discard"
	CheckedJSON = `{"kind":"discard","checked":true}`
	RecheckJSON = `{"kind":"discard","checked":false}`
)

type checkedState struct {
	Kind    string `json:"kind"`
	Checked bool   `json:"checked"`
}

func isChecked(raw string) bool {
	var state checkedState
	if err := codec.DecodeJSON([]byte(raw), &state); err != nil {
		return false
	}
	return state.Kind == RetryKind && state.Checked
}
