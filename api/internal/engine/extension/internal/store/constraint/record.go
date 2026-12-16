package constraint

type Record struct {
	Extension string `gorm:"primaryKey"`
	Folders   []byte
}

func (Record) TableName() string { return "extension_constraints" }
