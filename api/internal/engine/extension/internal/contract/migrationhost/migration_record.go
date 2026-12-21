package migrationhost

type MigrationRecord struct {
	Extension string `gorm:"primaryKey"`
	Entries   []byte
}
