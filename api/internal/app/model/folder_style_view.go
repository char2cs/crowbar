package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
)

type FolderStyleView struct {
	Icon      string `json:"icon,omitempty"`
	TitleFrom string `json:"titleFrom,omitempty"`
	Font      string `json:"font,omitempty"`
	Label     string `json:"label,omitempty"`
	Subtext   string `json:"subtext,omitempty"`
	View      string `json:"view,omitempty"`
}

func FolderStyleViewOf(
	source style.Style,
) FolderStyleView {
	return FolderStyleView{
		Icon:      source.Icon,
		TitleFrom: string(source.TitleFrom),
		Font:      string(source.Font),
		Label:     source.Label,
		Subtext:   source.Subtext,
		View:      source.View,
	}
}
