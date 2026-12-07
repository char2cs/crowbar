package store

const ignoreTable = "ignore_patterns"

type ignoreRow struct {
	Folder   string `gorm:"column:folder;primaryKey"`
	Position int    `gorm:"column:position;primaryKey"`
	Space    string `gorm:"column:space;index"`
	Pattern  string `gorm:"column:pattern"`
}

func (ignoreRow) TableName() string {
	return ignoreTable
}
