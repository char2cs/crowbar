package persisted_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestEntryRecordRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		entry stored.Entry
	}{
		{
			"folder badge",
			stored.Entry{
				Key:      subject.Key{Owner: "git", Space: "s1", Target: subject.Target{Kind: subject.TargetFolder, ID: "f1"}, Surface: "row.badges"},
				Items:    json.RawMessage(`[{"kind":"badge","data":{"text":"M"}}]`),
				Revision: 3,
			},
		},
		{
			"file chip",
			stored.Entry{
				Key:      subject.Key{Owner: "git", Space: "s2", Target: subject.Target{Kind: subject.TargetFile, ID: "a.go"}, Surface: "row.chips"},
				Items:    json.RawMessage(`[]`),
				Revision: 0,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := persisted.RecordOf(tt.entry)

			assert.Equal(t, tt.entry, record.Entry())
			assert.Equal(t, "extension_decorations", record.TableName())
		})
	}
}
