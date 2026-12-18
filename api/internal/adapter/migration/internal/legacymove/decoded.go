package legacymove

import (
	"encoding/json"
	"slices"
)

type Decoded struct {
	Move
	Dropped bool
}

func droppedMoveFields() (
	fields []string,
) {
	return []string{"branchOut", "branch", "base", "repo"}
}

func unsetMoveValues() (
	values []string,
) {
	return []string{"", "\"\"", "false", "null"}
}

func Decode(
	body []byte,
) (
	move Decoded,
	ok bool,
) {
	if json.Unmarshal(body, &move) != nil {
		return Decoded{}, false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return Decoded{}, false
	}
	move.Dropped = slices.ContainsFunc(droppedMoveFields(), func(name string) bool {
		return !slices.Contains(unsetMoveValues(), string(fields[name]))
	})
	return move, true
}

func (m Decoded) IsPlain() (
	plain bool,
) {
	return m.To != ""
}
