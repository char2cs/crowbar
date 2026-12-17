//go:build testhooks

package main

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
		run    func(exitRequest, []string) []string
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
			assert.Equal(t, tt.want, tt.run(exitRequest{Commit: tt.commit, Fact: tt.fact}, tt.facts))
		})
	}
}

func exitsOf(
	request exitRequest,
	facts []string,
) (
	exits []string,
) {
	current := ""
	trigger := &exitTrigger{exit: func() { exits = append(exits, current) }}
	if request.Commit > 0 || request.Fact != "" {
		trigger.arm(request)
	}
	for _, observed := range facts {
		current = observed
		trigger.observe(observed)
	}
	return exits
}

func exitsAfterDisarm(
	request exitRequest,
	facts []string,
) (
	exits []string,
) {
	current := ""
	trigger := &exitTrigger{exit: func() { exits = append(exits, current) }}
	trigger.arm(request)
	trigger.disarm()
	for _, observed := range facts {
		current = observed
		trigger.observe(observed)
	}
	return exits
}
