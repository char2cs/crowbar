package flow_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/flow"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func listing() check.Listing {
	return check.Listing{Files: map[string]string{"flows/new.md": "", "ui/a.svg": ""}}
}

func declared() flow.Declaration {
	return flow.Declaration{ID: "new", Question: "What?", Instructions: "flows/new.md"}
}

type checkCase struct {
	name   string
	change func(*flow.Declaration)
	key    string
}

func TestCheck(t *testing.T) {
	tests := []checkCase{
		{name: "the least a flow says", change: func(*flow.Declaration) {}},
		{name: "a badge with a drawing", change: func(d *flow.Declaration) { d.Badge = &flow.Badge{Icon: "ui/a.svg", Label: "New"} }},
		{name: "an id with a space", change: func(d *flow.Declaration) { d.ID = "a b" }, key: "contributes.flows[0].id"},
		{name: "a blank question", change: func(d *flow.Declaration) { d.Question = " " }, key: "contributes.flows[0].question"},
		{name: "no instructions", change: func(d *flow.Declaration) { d.Instructions = "" }, key: "contributes.flows[0].instructions"},
		{name: "instructions not listed", change: func(d *flow.Declaration) { d.Instructions = "flows/gone.md" }, key: "contributes.flows[0].instructions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt checkCase) run(
	t *testing.T,
) {
	changed := declared()
	tt.change(&changed)

	err := flow.Check(listing(), []flow.Declaration{changed})

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, tt.key, bad.Key)
}

func TestIDs(t *testing.T) {
	assert.Equal(t, []string{"new"}, flow.IDs([]flow.Declaration{declared()}))
}
