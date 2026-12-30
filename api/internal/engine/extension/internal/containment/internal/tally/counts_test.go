package tally_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment/internal/tally"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

type countCase struct {
	name   string
	tries  int
	broken bool
	want   map[string]string
}

func addTimes(
	counted tally.Tally,
	times int,
) (
	broke bool,
) {
	for range times {
		broke = counted.Add("a", "no")
	}
	return broke
}

func (tt countCase) check(t *testing.T) {
	counted := tally.New()

	broke := addTimes(counted, tt.tries)

	assert.Equal(t, tt.broken, broke)
	assert.Equal(t, tt.broken, counted.Broken("a"))
	assert.False(t, counted.Broken("b"))
	assert.Equal(t, tt.want, counted.Reasons())
}

func TestCounts(t *testing.T) {
	tests := []countCase{
		{name: "short of the limit nothing is broken", tries: ceiling.FailuresInARow - 1, want: map[string]string{}},
		{name: "the limit breaks it with its last reason", tries: ceiling.FailuresInARow, broken: true, want: map[string]string{"a": "no"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
