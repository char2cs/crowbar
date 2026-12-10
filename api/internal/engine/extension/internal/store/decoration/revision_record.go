package decoration

type RevisionRecord struct {
	Space string `gorm:"primaryKey"`
	Value uint64
}

func (RevisionRecord) TableName() string { return "extension_decoration_revisions" }
