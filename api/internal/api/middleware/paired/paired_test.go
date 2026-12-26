package paired_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
)

func storedClient() paired.Client {
	return paired.Client{ID: "c1", Name: "phone"}
}

type pairedClientCase struct {
	name   string
	store  bool
	want   paired.Client
	wantOK bool
}

func (tt pairedClientCase) run(
	t *testing.T,
) {
	t.Parallel()
	ctx := context.Background()
	if tt.store {
		ctx = paired.With(ctx, storedClient())
	}

	got, ok := paired.From(ctx)

	assert.Equal(t, tt.wantOK, ok)
	assert.Equal(t, tt.want, got)
}

func TestPairedClient_RoundTripsThroughTheContext(t *testing.T) {
	t.Parallel()
	tests := []pairedClientCase{
		{name: "absent by default"},
		{name: "set client is returned", store: true, want: storedClient(), wantOK: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
