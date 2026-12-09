package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestUnviewedSet(t *testing.T) {
	tests := []struct {
		name string
		act  func(set *lifecycle.UnviewedSet)
		want bool
	}{
		{name: "empty set has nothing", act: func(*lifecycle.UnviewedSet) {}},
		{name: "added thread is held", act: func(set *lifecycle.UnviewedSet) { set.Add("t1") }, want: true},
		{name: "removed thread is gone", act: func(set *lifecycle.UnviewedSet) {
			set.Add("t1")
			set.Remove("t1")
		}},
		{name: "removing another thread keeps it", act: func(set *lifecycle.UnviewedSet) {
			set.Add("t1")
			set.Remove("t2")
		}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			set := lifecycle.NewUnviewedSet()
			tc.act(set)
			require.Equal(t, tc.want, set.Has("t1"))
		})
	}
}
