package migration

type LegacyFate string

const (
	FatePlaced        LegacyFate = "placed"
	FateRehungToRoot  LegacyFate = "rehung_to_root"
	FateUnplaced      LegacyFate = "unplaced"
	FateDroppedOrphan LegacyFate = "dropped_orphans"
)
