package table

type Floor struct {
	Source string `gorm:"primaryKey"`
	Seq    int64  `gorm:"not null"`
}

func (Floor) TableName() string {
	return "log_floors"
}
