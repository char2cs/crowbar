package modal_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/modal"
)

type testCheckCase struct {
	name   string
	modals []modal.Declaration
	bad    bool
}

func TestCheck(t *testing.T) {
	valid := modal.Declaration{ID: "m", Title: "M", Entry: "m.html", Size: "small", Params: []string{"folder"}}
	tests := []testCheckCase{
		{"valid", []modal.Declaration{valid}, false},
		{"missing title", []modal.Declaration{{ID: "m", Entry: "m.html", Size: "small"}}, true},
		{"bad size", []modal.Declaration{{ID: "m", Title: "M", Entry: "m.html", Size: "huge"}}, true},
		{"bad param", []modal.Declaration{{ID: "m", Title: "M", Entry: "m.html", Size: "full", Params: []string{"nothing"}}}, true},
		{"repeated id", []modal.Declaration{valid, valid}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckCase) run(
	t *testing.T,
) {
	err := modal.Check(tt.modals)

	if tt.bad {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}
