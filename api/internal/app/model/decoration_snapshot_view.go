package model

type DecorationSnapshotView struct {
	Revision uint64                `json:"revision"`
	Entries  []DecorationEntryView `json:"entries"`
}
