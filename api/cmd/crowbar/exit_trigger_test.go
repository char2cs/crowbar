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
		disarm bool
		facts  []string
		want   []string
	}{
		{name: "unarmed never exits", facts: []string{"a", "b"}},
		{name: "exits at the nth commit", commit: 2, facts: []string{"a", "b", "c"}, want: []string{"b"}},
		{name: "first commit", commit: 1, facts: []string{"a", "b"}, want: []string{"a"}},
		{name: "exits at a fact type", fact: "b", facts: []string{"a", "b", "c"}, want: []string{"b"}},
		{name: "a disarmed fact never exits", fact: "b", disarm: true, facts: []string{"a", "b"}},
		{name: "a disarmed commit never exits", commit: 1, disarm: true, facts: []string{"a", "b"}},
		{name: "unseen fact type never exits", fact: "z", facts: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, exitsOf(tt.commit, tt.fact, tt.disarm, tt.facts))
		})
	}
}

func exitsOf(
	commit int64,
	fact string,
	disarm bool,
	facts []string,
) (
	exits []string,
) {
	current := ""
	trigger := &exitTrigger{exit: func() { exits = append(exits, current) }}
	if commit > 0 {
		trigger.armAtCommit(commit)
	}
	if fact != "" {
		trigger.armAtFact(fact)
	}
	if disarm {
		trigger.disarm()
	}
	for _, observed := range facts {
		current = observed
		trigger.observe(observed)
	}
	return exits
}
