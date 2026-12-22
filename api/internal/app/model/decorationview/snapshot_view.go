package decorationview

type SnapshotView struct {
	Revision uint64      `json:"revision"`
	Entries  []EntryView `json:"entries"`
}
