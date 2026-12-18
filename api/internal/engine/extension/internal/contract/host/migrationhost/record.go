package migrationhost

type Record struct {
	Extension string `gorm:"primaryKey"`
	Entries   []byte
}
