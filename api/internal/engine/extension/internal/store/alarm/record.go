package alarm

type Record struct {
	ID      string `gorm:"primaryKey"`
	Owner   string
	SpaceID string
	Key     string
	AtMs    int64
	Local   string
	Receipt string
}

func (Record) TableName() string { return "extension_alarms" }
