package log

type logDeadLetter struct {
	EventID    string `gorm:"primaryKey"`
	Subscriber string `gorm:"primaryKey"`
	Attempts   int    `gorm:"not null"`
	Reason     string `gorm:"not null"`
	Failed     int64  `gorm:"not null"`
}
