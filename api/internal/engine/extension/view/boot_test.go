package view_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

type bootCase struct {
	name    string
	blamed  []domain.ExtensionID
	failure error
}

func TestBoot(t *testing.T) {
	refused := errors.New("refused")
	tests := []bootCase{
		{"a clean boot", nil, nil},
		{"a blamed boot is not an error", []domain.ExtensionID{"demo"}, nil},
		{"a failing boot", nil, refused},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c bootCase) check(t *testing.T) {
	ran := 0
	run := view.Boot(func(context.Context) (
		[]domain.ExtensionID,
		error,
	) {
		ran++
		return c.blamed, c.failure
	})

	err := run(t.Context())

	require.ErrorIs(t, err, c.failure)
	require.Equal(t, 1, ran)
}
