package variant_test

import (
	"context"
	"maps"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestPaneQueryExpectations(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		failOn  map[string]error
		wantErr error
	}{
		{name: "text contains the expectation", text: "Agent: done"},
		{name: "text lacks the expectation", text: "nothing", wantErr: variant.ErrUnexpected},
		{name: "query fails", failOn: map[string]error{"query:chat": errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.paneText = tc.text
			maps.Copy(r.failOn, tc.failOn)
			then := []scenario.Check{{Pane: &scenario.PaneQuery{Label: "chat", Expect: "done"}}}
			job := jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, then)
			require.ErrorIs(t, variant.NewPlayer(engine.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}
