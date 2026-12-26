package record

const IgnoreTable = "ignore_patterns"

type IgnoreRow struct {
	Folder   string `gorm:"column:folder;primaryKey"`
	Position int    `gorm:"column:position;primaryKey"`
	Space    string `gorm:"column:space;index"`
	Pattern  string `gorm:"column:pattern"`
}

func (IgnoreRow) TableName() string {
	return IgnoreTable
}
