package job_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

func TestNewShelf_KeepsMoreThanASmallJobPrints(t *testing.T) {
	shelf, err := job.NewShelf(t.TempDir())
	require.NoError(t, err)
	kept, err := shelf.Open("ext", "k")
	require.NoError(t, err)

	_, err = kept.Output().Write(make([]byte, 1<<20))

	require.NoError(t, err)
	_, total, err := shelf.Read("ext", "k", work.Output, 0, 0)
	require.NoError(t, err)
	require.Equal(t, int64(1<<20), total)
}
