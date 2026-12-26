package snapshot

type Fate string

const (
	FatePlaced        Fate = "placed"
	FateRehungToRoot  Fate = "rehung_to_root"
	FateUnplaced      Fate = "unplaced"
	FateDroppedOrphan Fate = "dropped_orphans"
)
