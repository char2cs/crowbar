package model

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func ReadState(
	t *testing.T,
	sess *session.Session,
) (
	state State,
) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(sess.Home().Root, StateFile))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &state))
	return state
}

func OwnerKeys(
	state State,
) (
	keys []string,
) {
	for _, folder := range state.Folders {
		keys = append(keys, folder.OwnerKey)
	}
	return keys
}
