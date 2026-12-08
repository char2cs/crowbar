package migration

import (
	"encoding/json"
	"slices"
)

type moveLegacy struct {
	Phase     string `json:"phase"`
	RequestID string `json:"requestId"`
	To        string `json:"to"`
	dropped   bool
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

func decodeLegacyMove(
	body []byte,
) (
	move moveLegacy,
	ok bool,
) {
	if json.Unmarshal(body, &move) != nil {
		return moveLegacy{}, false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return moveLegacy{}, false
	}
	move.dropped = slices.ContainsFunc(droppedMoveFields(), func(name string) bool {
		return !slices.Contains(unsetMoveValues(), string(fields[name]))
	})
	return move, true
}

func (m moveLegacy) isPlain() (
	plain bool,
) {
	return m.To != ""
}
