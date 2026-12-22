package entry

const Table = "extension_entries"

type entryRow struct {
	Owner    string `gorm:"column:owner;primaryKey"`
	Name     string `gorm:"column:name;primaryKey"`
	Value    []byte `gorm:"column:value"`
	Revision uint64 `gorm:"column:revision"`
	Deleted  bool   `gorm:"column:deleted"`
}

func (entryRow) TableName() string {
	return Table
}
