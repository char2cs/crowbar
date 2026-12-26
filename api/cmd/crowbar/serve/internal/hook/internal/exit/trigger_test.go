//go:build testhooks

package exit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExitTrigger_Observe(
	t *testing.T,
) {
	tests := []struct {
		name   string
		commit int64
		fact   string
		run    func(Request, []string) []string
		facts  []string
		want   []string
	}{
		{name: "unarmed never exits", run: exitsOf, facts: []string{"a", "b"}},
		{name: "exits at the nth commit", run: exitsOf, commit: 2, facts: []string{"a", "b", "c"}, want: []string{"b"}},
		{name: "first commit", run: exitsOf, commit: 1, facts: []string{"a", "b"}, want: []string{"a"}},
		{name: "exits at a fact type", run: exitsOf, fact: "b", facts: []string{"a", "b", "c"}, want: []string{"b"}},
		{name: "a disarmed fact never exits", run: exitsAfterDisarm, fact: "b", facts: []string{"a", "b"}},
		{name: "a disarmed commit never exits", run: exitsAfterDisarm, commit: 1, facts: []string{"a", "b"}},
		{name: "unseen fact type never exits", run: exitsOf, fact: "z", facts: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.run(Request{Commit: tt.commit, Fact: tt.fact}, tt.facts))
		})
	}
}

func exitsOf(
	request Request,
	facts []string,
) (
	exits []string,
) {
	current := ""
	trigger := &trigger{exit: func() { exits = append(exits, current) }}
	if request.Commit > 0 || request.Fact != "" {
		trigger.Arm(request)
	}
	for _, observed := range facts {
		current = observed
		trigger.Observe(observed)
	}
	return exits
}

func exitsAfterDisarm(
	request Request,
	facts []string,
) (
	exits []string,
) {
	current := ""
	trigger := &trigger{exit: func() { exits = append(exits, current) }}
	trigger.Arm(request)
	trigger.Disarm()
	for _, observed := range facts {
		current = observed
		trigger.Observe(observed)
	}
	return exits
}

func TestArmedFromEnv(
	t *testing.T,
) {
	tests := []struct {
		name    string
		raw     string
		commits int
		exits   int
	}{
		{name: "unset never exits", raw: "", commits: 5, exits: 0},
		{name: "exits at the nth commit", raw: "3", commits: 5, exits: 1},
		{name: "first commit", raw: "1", commits: 1, exits: 1},
		{name: "garbage is ignored", raw: "soon", commits: 5, exits: 0},
		{name: "zero is ignored", raw: "0", commits: 5, exits: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.exits, exitsAfter(tc.raw, tc.commits))
		})
	}
}

func exitsAfter(
	raw string,
	commits int,
) (
	exits int,
) {
	trigger := armedFromEnv(raw, func() { exits++ })
	for range commits {
		trigger.Observe("commit")
	}
	return exits
}
