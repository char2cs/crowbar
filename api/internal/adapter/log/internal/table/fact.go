package table

type Fact struct {
	Source  string `gorm:"primaryKey"`
	Seq     int64  `gorm:"primaryKey"`
	ID      string `gorm:"not null"`
	Name    string `gorm:"not null"`
	Payload []byte
	Created int64 `gorm:"not null;index"`
}

func (Fact) TableName() string {
	return "log_facts"
}
