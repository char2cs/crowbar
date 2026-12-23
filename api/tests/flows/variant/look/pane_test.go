package look_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestPaneQueryExpectations(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name    string
		text    string
		failOn  map[string]error
		wantErr error
	}{
		{name: "text contains the expectation", text: "Agent: done"},
		{name: "text lacks the expectation", text: "nothing", wantErr: ledger.ErrUnexpected},
		{name: "query fails", failOn: map[string]error{"query:chat": errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.PaneText = tc.text
			maps.Copy(r.FailOn, tc.failOn)
			then := []script.Check{{Pane: &inspect.PaneQuery{Label: "chat", Expect: "done"}}}
			job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, then)
			require.ErrorIs(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
		})
	}
}

func TestPaneCheckExpectations(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name    string
		value   string
		failOn  map[string]error
		wantErr error
	}{
		{name: "pointers match", value: `{"composer":{"text":"hi","chips":[1,2]}}`},
		{name: "pointer differs", value: `{"composer":{"text":"no"}}`, wantErr: ledger.ErrUnexpected},
		{name: "eval fails", failOn: map[string]error{"eval:chat:read()": errBoom}, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := fakerig.New()
			r.PaneValue = tc.value
			maps.Copy(r.FailOn, tc.failOn)
			check := &inspect.PaneCheck{Label: "chat", Script: "read()", Expect: map[string]any{"/composer/text": "hi"}}
			job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{PaneAt: check}})
			err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestPaneCheckWaitsUntilTheDeadline(t *testing.T) {
	r := fakerig.New()
	r.PaneValue = `{"composer":{"text":"later"}}`
	check := &inspect.PaneCheck{Label: "chat", Script: "read()", Expect: map[string]any{"/composer/text": "hi"}, Deadline: 50 * time.Millisecond}
	job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{PaneAt: check}})
	err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
	require.ErrorIs(t, err, ledger.ErrUnexpected)
	reads := 0
	for _, op := range r.Ops() {
		if op == "eval:chat:read()" {
			reads++
		}
	}
	require.Greater(t, reads, 1)
}

func TestPaneCheckWaitsForAPageThatIsNotThereYet(t *testing.T) {
	r := fakerig.New()
	r.FailOn["eval:chat:read()"] = observe.ErrNoPane
	check := &inspect.PaneCheck{Label: "chat", Script: "read()", Expect: map[string]any{"/composer/text": "hi"}, Deadline: 50 * time.Millisecond}
	job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{PaneAt: check}})
	err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
	require.ErrorIs(t, err, observe.ErrNoPane)
	reads := 0
	for _, op := range r.Ops() {
		if op == "eval:chat:read()" {
			reads++
		}
	}
	require.Greater(t, reads, 1)
}

func TestPaneCheckRefusesAReplyThatIsNotJSON(t *testing.T) {
	r := fakerig.New()
	r.PaneValue = "undefined"
	check := &inspect.PaneCheck{Label: "chat", Script: "read()", Expect: map[string]any{"/composer/text": "hi"}}
	job := playbook.Job(condition.VariantSteady, []script.Step{playbook.Post("a")}, []script.Check{{PaneAt: check}})
	err := play.NewActor(daemon.V1, r).Execute(context.Background(), job)
	var syntax *json.SyntaxError
	require.ErrorAs(t, err, &syntax)
}
