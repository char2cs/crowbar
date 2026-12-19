package decoration

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type EntryRecord struct {
	Owner      string `gorm:"primaryKey"`
	Space      string `gorm:"primaryKey;index"`
	TargetKind string `gorm:"primaryKey"`
	TargetID   string `gorm:"primaryKey"`
	Surface    string `gorm:"primaryKey"`
	Items      []byte
	Revision   uint64
}

func (EntryRecord) TableName() string { return "extension_decorations" }

func recordOf(
	entry Entry,
) (
	record EntryRecord,
) {
	return EntryRecord{
		Owner:      entry.Key.Owner.String(),
		Space:      entry.Key.Space,
		TargetKind: string(entry.Key.Target.Kind),
		TargetID:   entry.Key.Target.ID,
		Surface:    entry.Key.Surface,
		Items:      []byte(entry.Items),
		Revision:   entry.Revision,
	}
}

func (r EntryRecord) entry() (entry Entry) {
	return Entry{
		Key: Key{
			Owner:   extension.ID(r.Owner),
			Space:   r.Space,
			Target:  Target{Kind: TargetKind(r.TargetKind), ID: r.TargetID},
			Surface: r.Surface,
		},
		Items:    json.RawMessage(r.Items),
		Revision: r.Revision,
	}
}
