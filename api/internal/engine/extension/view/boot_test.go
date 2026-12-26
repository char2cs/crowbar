package view_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/admin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
)

type bootCase struct {
	name    string
	blamed  []extension.ID
	failure error
}

func TestBoot(t *testing.T) {
	refused := errors.New("refused")
	tests := []bootCase{
		{"a clean boot", nil, nil},
		{"a blamed boot is not an error", []extension.ID{"demo"}, nil},
		{"a failing boot", nil, refused},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c bootCase) check(t *testing.T) {
	process := &bootingProcess{blamed: c.blamed, failure: c.failure}

	err := view.Boot(process)(t.Context())

	require.ErrorIs(t, err, c.failure)
	require.Equal(t, 1, process.ran)
}

type bootingProcess struct {
	admin.Process
	blamed  []extension.ID
	failure error
	ran     int
}

func (p *bootingProcess) Boot(
	context.Context,
) (
	blamed []extension.ID,
	err error,
) {
	p.ran++
	return p.blamed, p.failure
}
