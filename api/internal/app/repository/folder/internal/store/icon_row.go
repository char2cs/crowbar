package store

import "strings"

const (
	iconsTable  = "icon_refs"
	ImagePrefix = "image:"
)

type iconRow struct {
	Folder string `gorm:"column:folder;primaryKey"`
	Space  string `gorm:"column:space;index"`
	Ref    string `gorm:"column:ref"`
}

func (iconRow) TableName() string {
	return iconsTable
}

func ImageDigest(
	icon string,
) (
	digest string,
	ok bool,
) {
	return strings.CutPrefix(icon, ImagePrefix)
}
