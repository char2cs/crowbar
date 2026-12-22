package blob

const Table = "extension_blobs"

type Row struct {
	Owner string `gorm:"column:owner;primaryKey"`
	Name  string `gorm:"column:name;primaryKey"`
	Ref   string `gorm:"column:ref;index"`
	Size  int64  `gorm:"column:size"`
}

func (Row) TableName() string {
	return Table
}
