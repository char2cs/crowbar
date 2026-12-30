package keep_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

func TestCabinet_ReadsByOffset(t *testing.T) {
	shelf := shelved(t)
	_, err := opened(t, shelf, "k").Output().Write([]byte("abcdef"))
	require.NoError(t, err)
	tests := []struct {
		name   string
		offset int64
		length int
		want   string
	}{
		{"the start", 0, 2, "ab"},
		{"the middle", 2, 3, "cde"},
		{"more than there is", 4, 100, "ef"},
		{"the end", 6, 1, ""},
		{"past the end", 60, 1, ""},
		{"nothing", 0, 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, total, err := shelf.Read(owner, "k", work.Output, tt.offset, tt.length)

			require.NoError(t, err)
			assert.Equal(t, tt.want, string(data))
			assert.Equal(t, int64(6), total)
		})
	}
}

func TestCabinet_Forget(t *testing.T) {
	shelf := shelved(t)
	_, err := opened(t, shelf, "k").Output().Write([]byte("x"))
	require.NoError(t, err)

	require.NoError(t, shelf.Forget(owner, "k"))

	_, _, err = shelf.Read(owner, "k", work.Output, 0, all)
	require.ErrorIs(t, err, fault.ErrNotFound)
	require.NoError(t, shelf.Forget(owner, "k"), "again")
}

func TestCabinet_KnowsOnlyWhatItWasGiven(t *testing.T) {
	shelf := shelved(t)
	opened(t, shelf, "k")
	tests := []struct {
		name  string
		owner extension.ID
		key   string
		which work.Which
	}{
		{"another key", owner, "other", work.Output},
		{"another owner", "ext-b", "k", work.Output},
		{"neither output nor log", owner, "k", work.Which(9)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := shelf.Read(tt.owner, tt.key, tt.which, 0, all)

			assert.Error(t, err)
		})
	}
}

func TestCabinet_OpeningAgainStartsEmpty(t *testing.T) {
	shelf := shelved(t)
	_, err := opened(t, shelf, "k").Output().Write([]byte("old"))
	require.NoError(t, err)

	opened(t, shelf, "k")

	assert.Empty(t, content(t, shelf, "k", work.Output))
}
