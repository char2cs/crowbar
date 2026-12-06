package log

type logFact struct {
	Source  string `gorm:"primaryKey"`
	Seq     int64  `gorm:"primaryKey"`
	ID      string `gorm:"not null"`
	Name    string `gorm:"not null"`
	Payload []byte
	Created int64 `gorm:"not null;index"`
}
