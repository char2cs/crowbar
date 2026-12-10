package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestFileContentViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source domain.FileContent
		want   model.FileContentView
	}{
		{"text", domain.FileContent{Content: "hi"}, model.FileContentView{Content: "hi"}},
		{
			"encoded",
			domain.FileContent{Content: "aGk=", Encoding: "base64"},
			model.FileContentView{Content: "aGk=", Encoding: "base64"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.FileContentViewOf(tc.source))
		})
	}
}
