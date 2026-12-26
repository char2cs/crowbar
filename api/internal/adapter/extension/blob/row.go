package blob

type Row struct {
	Owner string `gorm:"column:owner;primaryKey"`
	Name  string `gorm:"column:name;primaryKey"`
	Ref   string `gorm:"column:ref;index"`
	Size  int64  `gorm:"column:size"`
}

func (Row) TableName() string {
	return "extension_blobs"
}
