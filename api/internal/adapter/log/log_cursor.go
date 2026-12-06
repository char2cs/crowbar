package log

type logCursor struct {
	Subscriber string `gorm:"primaryKey"`
	Source     string `gorm:"primaryKey"`
	Seq        int64  `gorm:"not null"`
}
