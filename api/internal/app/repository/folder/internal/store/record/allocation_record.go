package record

const AllocationsTable = "allocations"

type AllocationRecord struct {
	Space     string `json:"space"     gorm:"column:space;primaryKey"`
	Path      string `json:"path"      gorm:"column:path;primaryKey"`
	Extension string `json:"extension" gorm:"column:extension"`
}

func (AllocationRecord) TableName() string {
	return AllocationsTable
}
