package store

type IdempotencyRecord struct {
	Client    string `gorm:"primaryKey"`
	Key       string `gorm:"primaryKey"`
	Digest    string
	Result    []byte
	Done      bool
	ExpiresAt int64 `gorm:"index"`
}
