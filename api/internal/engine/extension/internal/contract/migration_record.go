package contract

type MigrationRecord struct {
	Extension string `gorm:"primaryKey"`
	Entries   []byte
}
