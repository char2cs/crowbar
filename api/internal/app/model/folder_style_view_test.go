package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
)

func TestFolderStyleViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source style.Style
		want   model.FolderStyleView
	}{
		{"empty", style.Style{}, model.FolderStyleView{}},
		{
			"full",
			style.Style{
				Icon:      "branch",
				TitleFrom: style.TitleFromThread,
				Font:      style.FontMono,
				Label:     "main",
				Subtext:   "+1",
				View:      "repo",
			},
			model.FolderStyleView{
				Icon:      "branch",
				TitleFrom: "thread",
				Font:      "mono",
				Label:     "main",
				Subtext:   "+1",
				View:      "repo",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.FolderStyleViewOf(tc.source))
		})
	}
}
