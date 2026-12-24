package record

import "github.com/char2cs/crowbar/api/internal/adapter/blob"

import "strings"

const (
	IconsTable  = blob.IconsTable
	ImagePrefix = "image:"
)

type IconRow struct {
	Folder string `gorm:"column:folder;primaryKey"`
	Space  string `gorm:"column:space;index"`
	Ref    string `gorm:"column:ref"`
}

func (IconRow) TableName() string {
	return IconsTable
}

func ImageDigest(
	icon string,
) (
	digest string,
	ok bool,
) {
	return strings.CutPrefix(icon, ImagePrefix)
}
