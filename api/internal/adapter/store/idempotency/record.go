package idempotency

type Record struct {
	Client    string `gorm:"primaryKey"`
	Key       string `gorm:"primaryKey"`
	Digest    string
	Result    []byte
	Done      bool
	ExpiresAt int64 `gorm:"index"`
}

func (Record) TableName() string {
	return "idempotency_records"
}
