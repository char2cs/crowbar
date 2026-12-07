package model_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

func TestFileContent_MarshalJSON(t *testing.T) {
	cases := []struct {
		name    string
		content model.FileContent
		want    string
	}{
		{
			name:    "text omits encoding",
			content: model.FileContent{Content: "hello"},
			want:    `{"content":"hello"}`,
		},
		{
			name:    "binary carries its encoding",
			content: model.FileContent{Content: "AAE=", Encoding: "base64"},
			want:    `{"content":"AAE=","encoding":"base64"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.content)
			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}
