package offer_test

import (
	"io/fs"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type reviewCase struct {
	name    string
	reading error
	staged  bool
	found   bool
	wantErr error
}

func (tt reviewCase) check(t *testing.T) {
	given := newWorld(t)
	given.catalog.err = tt.reading
	if tt.staged {
		given.stageUpdate(t)
	}
	_, reviewer := given.build()

	review, found, err := reviewer.Waiting(t.Context(), demoID)

	require.ErrorIs(t, err, tt.wantErr)
	require.Equal(t, tt.found, found)
	assert.Equal(t, tt.found, slices.Equal(review.Grants, []string{"net:example.org"}))
}

func TestReviews_Waiting(t *testing.T) {
	tests := []reviewCase{
		{name: "nothing is installed"},
		{name: "a staged update asking for more waits", staged: true, found: true},
		{name: "a staged package that is gone does not wait", staged: true, reading: fs.ErrNotExist},
		{name: "a staged package that cannot be read is reported", staged: true, reading: errBroken, wantErr: errBroken},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
