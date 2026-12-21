package unviewed_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
)

func TestUnviewedSet(t *testing.T) {
	tests := []struct {
		name string
		act  func(set unviewed.ViewedState)
		want bool
	}{
		{name: "empty set has nothing", act: func(unviewed.ViewedState) {}},
		{name: "added thread is held", act: func(set unviewed.ViewedState) { set.Add("t1") }, want: true},
		{name: "removed thread is gone", act: func(set unviewed.ViewedState) {
			set.Add("t1")
			set.Remove("t1")
		}},
		{name: "removing another thread keeps it", act: func(set unviewed.ViewedState) {
			set.Add("t1")
			set.Remove("t2")
		}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			set := unviewed.NewViewedState()
			tc.act(set)
			require.Equal(t, tc.want, set.Has("t1"))
		})
	}
}
