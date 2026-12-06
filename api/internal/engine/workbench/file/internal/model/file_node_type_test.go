package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

func TestFileNodeType_WireValues(t *testing.T) {
	cases := []struct {
		name     string
		nodeType model.FileNodeType
		want     string
	}{
		{name: "file", nodeType: model.FileNodeTypeFile, want: "file"},
		{name: "directory", nodeType: model.FileNodeTypeDirectory, want: "directory"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(model.FileNode{Name: "n", Path: "n", Type: tc.nodeType})
			require.NoError(t, err)
			assert.JSONEq(t, `{"name":"n","path":"n","type":"`+tc.want+`"}`, string(got))
		})
	}
}
