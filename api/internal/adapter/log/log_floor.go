package log

type logFloor struct {
	Source string `gorm:"primaryKey"`
	Seq    int64  `gorm:"not null"`
}
