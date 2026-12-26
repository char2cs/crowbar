package persisted

type CountRecord struct {
	Owner string `gorm:"primaryKey"`
	File  bool   `gorm:"primaryKey"`
	Value int
}

func (CountRecord) TableName() string { return "extension_decoration_counts" }
