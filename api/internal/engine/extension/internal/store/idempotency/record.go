package idempotency

type Record struct {
	Key       string `gorm:"primaryKey"`
	Digest    string
	Result    []byte
	ExpiresAt int64 `gorm:"index"`
}
