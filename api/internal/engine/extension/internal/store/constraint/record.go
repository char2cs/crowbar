package constraint

type Record struct {
	Extension string `gorm:"primaryKey"`
	Folders   []byte
}
