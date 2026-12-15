package discard

import "encoding/json"

const (
	RetryKind   = "discard"
	checkedJSON = `{"kind":"discard","checked":true}`
)

type checkedState struct {
	Kind    string `json:"kind"`
	Checked bool   `json:"checked"`
}

func isChecked(raw string) bool {
	var state checkedState
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return false
	}
	return state.Kind == RetryKind && state.Checked
}
