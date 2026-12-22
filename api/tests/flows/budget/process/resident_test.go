package process

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResidentBytes(t *testing.T) {
	bytes, err := residentBytes(os.Getpid())
	require.NoError(t, err)
	require.Greater(t, bytes, int64(kibibyte*kibibyte))
	_, err = residentBytes(0)
	require.Error(t, err)
}
