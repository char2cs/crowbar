package document

type documentRow struct {
	Key  string `gorm:"primaryKey"`
	Body []byte
}
