package variant_test

import (
	"context"
	"encoding/json"
	"maps"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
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
			require.ErrorIs(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestPaneCheckExpectations(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		failOn  map[string]error
		wantErr error
	}{
		{name: "pointers match", value: `{"composer":{"text":"hi","chips":[1,2]}}`},
		{name: "pointer differs", value: `{"composer":{"text":"no"}}`, wantErr: variant.ErrUnexpected},
		{name: "eval fails", failOn: map[string]error{"eval:chat:read()": errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.paneValue = tc.value
			maps.Copy(r.failOn, tc.failOn)
			check := &scenario.PaneCheck{Label: "chat", Script: "read()", Expect: map[string]any{"/composer/text": "hi"}}
			job := jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{PaneAt: check}})
			err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestPaneCheckWaitsUntilTheDeadline(t *testing.T) {
	r := newRig()
	r.paneValue = `{"composer":{"text":"later"}}`
	check := &scenario.PaneCheck{Label: "chat", Script: "read()", Expect: map[string]any{"/composer/text": "hi"}, Deadline: 50 * time.Millisecond}
	job := jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{PaneAt: check}})
	err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job)
	require.ErrorIs(t, err, variant.ErrUnexpected)
	reads := 0
	for _, op := range r.ops() {
		if op == "eval:chat:read()" {
			reads++
		}
	}
	require.Greater(t, reads, 1)
}

func TestPaneCheckRefusesAReplyThatIsNotJSON(t *testing.T) {
	r := newRig()
	r.paneValue = "undefined"
	check := &scenario.PaneCheck{Label: "chat", Script: "read()", Expect: map[string]any{"/composer/text": "hi"}}
	job := jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{PaneAt: check}})
	err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job)
	var syntax *json.SyntaxError
	require.ErrorAs(t, err, &syntax)
}
