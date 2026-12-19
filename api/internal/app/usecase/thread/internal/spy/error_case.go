package spy

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ErrCase struct {
	Name  string
	Run   func(usecase thread.Usecase) error
	Fail  error
	Calls []string
}

func RunErrCases(
	t *testing.T,
	cases []ErrCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc ErrCase,
) {
	t.Helper()
	fake, files := &Agent{}, &Files{}
	err := tc.Run(NewUsecase(fake, files))
	calls := append(fake.Calls, files.Calls...)
	if tc.Fail != nil {
		require.ErrorIs(t, err, tc.Fail)
		assert.Empty(t, calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.Calls, calls)

	failing, failingFiles := &Agent{Err: ErrEngine}, &Files{Err: ErrEngine}
	require.ErrorIs(t, tc.Run(NewUsecase(failing, failingFiles)), ErrEngine)
}
