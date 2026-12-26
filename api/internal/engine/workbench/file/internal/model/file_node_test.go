package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

func TestFileNode_MarshalJSON(t *testing.T) {
	cases := []struct {
		name string
		node model.FileNode
		want string
	}{
		{
			name: "leaf file omits children",
			node: model.FileNode{Name: "a.go", Path: "src/a.go", Type: model.FileNodeTypeFile},
			want: `{"name":"a.go","path":"src/a.go","type":"file"}`,
		},
		{
			name: "directory carries its children",
			node: model.FileNode{
				Name: "src",
				Path: "src",
				Type: model.FileNodeTypeDirectory,
				Children: []model.FileNode{
					{Name: "a.go", Path: "src/a.go", Type: model.FileNodeTypeFile},
				},
			},
			want: `{"name":"src","path":"src","type":"directory","children":[{"name":"a.go","path":"src/a.go","type":"file"}]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.node)
			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}
