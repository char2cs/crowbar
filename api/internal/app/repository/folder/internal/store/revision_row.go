package store

const revisionsTable = "space_revs"

type revisionRow struct {
	Space string `gorm:"column:space;primaryKey"`
	Rev   int64  `gorm:"column:rev"`
}

func (revisionRow) TableName() string {
	return revisionsTable
}
