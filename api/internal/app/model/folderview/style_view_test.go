package folderview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
)

func TestFolderStyleViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source style.Style
		want   folderview.StyleView
	}{
		{"empty", style.Style{}, folderview.StyleView{}},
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
			folderview.StyleView{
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
			assert.Equal(t, tc.want, folderview.StyleViewOf(tc.source))
		})
	}
}
