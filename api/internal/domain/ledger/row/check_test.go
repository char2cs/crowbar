package row_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type probe struct {
	Name string `json:"name"`
}

func TestCheck_NamedTurnNamedAndBody(t *testing.T) {
	named := func(p probe) bool { return p.Name != "" }
	good := row.Row{Kind: row.KindReasoning, TurnID: "T1", Body: json.RawMessage(`{"name":"a"}`)}
	unnamed := row.Row{Kind: row.KindReasoning, TurnID: "T1", Body: json.RawMessage(`{}`)}
	noTurn := row.Row{Kind: row.KindReasoning, Body: json.RawMessage(`{"name":"a"}`)}
	undecodable := row.Row{Kind: row.KindReasoning, TurnID: "T1", Body: json.RawMessage("{")}
	cases := []struct {
		name  string
		check func(row.Row) error
		row   row.Row
		ok    bool
	}{
		{"a named body", func(r row.Row) error { return row.CheckNamed(r, named) }, good, true},
		{"a body missing a field", func(r row.Row) error { return row.CheckNamed(r, named) }, unnamed, false},
		{"an undecodable body", func(r row.Row) error { return row.CheckNamed(r, named) }, undecodable, false},
		{"a turn row with its turn", func(r row.Row) error { return row.CheckTurnNamed(r, named) }, good, true},
		{"a turn row without a turn", func(r row.Row) error { return row.CheckTurnNamed(r, named) }, noTurn, false},
		{"a decodable body", row.CheckBody[probe], unnamed, true},
		{"an undecodable body alone", row.CheckBody[probe], undecodable, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verdicts()[tc.ok](t, tc.check(tc.row))
		})
	}
}

func verdicts() map[bool]func(*testing.T, error) {
	return map[bool]func(*testing.T, error){
		true:  assertPasses,
		false: assertRejected,
	}
}

func assertPasses(
	t *testing.T,
	err error,
) {
	t.Helper()
	assert.NoError(t, err)
}

func assertRejected(
	t *testing.T,
	err error,
) {
	t.Helper()
	assert.ErrorIs(t, err, row.ErrMalformed)
}
