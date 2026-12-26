package eventstore

type snapshotEntry struct {
	AggregateID string `gorm:"primaryKey;column:aggregate_id"`
	Version     int64  `gorm:"not null;column:version"`
	Data        []byte `gorm:"not null;column:data"`
}

func (snapshotEntry) TableName() string {
	return "snapshots"
}
