package persisted

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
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

func RecordOf(
	entry stored.Entry,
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

func (r EntryRecord) Entry() (entry stored.Entry) {
	return stored.Entry{
		Key: subject.Key{
			Owner:   extension.ID(r.Owner),
			Space:   r.Space,
			Target:  subject.Target{Kind: subject.TargetKind(r.TargetKind), ID: r.TargetID},
			Surface: r.Surface,
		},
		Items:    json.RawMessage(r.Items),
		Revision: r.Revision,
	}
}
