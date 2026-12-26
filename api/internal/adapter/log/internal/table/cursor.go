package table

type Cursor struct {
	Subscriber string `gorm:"primaryKey"`
	Source     string `gorm:"primaryKey"`
	Seq        int64  `gorm:"not null"`
}

func (Cursor) TableName() string {
	return "log_cursors"
}
