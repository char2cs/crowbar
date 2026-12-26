package testkit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestPauseLogPace(t *testing.T) {
	canceled := func() context.Context {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx
	}
	tests := []struct {
		name    string
		context func() context.Context
		wantErr bool
		want    []int
	}{
		{name: "records the pause", context: context.Background, want: []int{7}},
		{name: "canceled context records nothing", context: canceled, wantErr: true, want: []int{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			log := &testkit.PauseLog{}
			err := log.Pace(tc.context(), 7)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, append([]int{}, log.Recorded()...))
		})
	}
}
