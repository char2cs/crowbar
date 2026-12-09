package discard

import "encoding/json"

const checkedJSON = `{"checked":true}`

type checkedState struct {
	Checked bool `json:"checked"`
}

func isChecked(raw string) bool {
	var state checkedState
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return false
	}
	return state.Checked
}
