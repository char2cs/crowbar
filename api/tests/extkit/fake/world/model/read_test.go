package model_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
)

func TestReadState(t *testing.T) {
	_, sess := crowbar.OpenSession(t)
	tests := []struct {
		name     string
		state    model.State
		wantKeys []string
	}{
		{name: "an empty world", state: model.State{}},
		{
			name:     "owned folders in order",
			state:    model.State{Folders: []model.FolderRow{{ID: "f1", OwnerKey: "board-a"}, {ID: "f2", OwnerKey: "board-b"}}},
			wantKeys: []string{"board-a", "board-b"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(tt.state)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(sess.Home().Root, model.StateFile), raw, 0o600))
			read := model.ReadState(t, sess)
			require.Equal(t, tt.state, read)
			require.Equal(t, tt.wantKeys, model.OwnerKeys(read))
		})
	}
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
