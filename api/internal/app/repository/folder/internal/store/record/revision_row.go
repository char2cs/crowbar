package record

const RevisionsTable = "space_revs"

type RevisionRow struct {
	Space string `gorm:"column:space;primaryKey"`
	Rev   int64  `gorm:"column:rev"`
}

func (RevisionRow) TableName() string {
	return RevisionsTable
}
