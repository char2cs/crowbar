package store

import "strings"

const (
	iconsTable  = "icon_refs"
	imagePrefix = "image:"
)

type iconRow struct {
	Folder string `gorm:"column:folder;primaryKey"`
	Space  string `gorm:"column:space;index"`
	Ref    string `gorm:"column:ref"`
}

func (iconRow) TableName() string {
	return iconsTable
}

func imageRef(
	icon string,
) (
	ref string,
	ok bool,
) {
	return strings.CutPrefix(icon, imagePrefix)
}
