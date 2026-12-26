package table

type DeadLetter struct {
	Subscriber string `gorm:"primaryKey"`
	Source     string `gorm:"primaryKey"`
	Seq        int64  `gorm:"primaryKey"`
	Target     string
	Name       string `gorm:"not null"`
	Payload    []byte
	Reason     string `gorm:"not null"`
	Attempts   int    `gorm:"not null"`
	Created    int64  `gorm:"not null"`
}

func (DeadLetter) TableName() string {
	return "log_dead_letters"
}
