package chatimport

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const ConverterVersion = 6

const ImportAttempts = 3

const LegacyRecords = "legacy_records"

func SkippedKey(chatID string) string { return "skipped/" + chatID }

func ChangedKey(chatID string) string { return "changed/" + chatID }

func (r Recorded) Owed(
	chatID string,
	n int64,
) Duty {
	counts, converted := r.Marked(chatID)
	if !converted {
		if note, skipped := r.Noted(SkippedKey(chatID)); skipped && note.Counts["converter"] == ConverterVersion {
			return DutyNone
		}
		return DutyConvert
	}
	known := counts[LegacyRecords]
	note, noted := r.Noted(ChangedKey(chatID))
	unchanged := known == 0 || n == known
	rechecked := noted && note.Counts[LegacyRecords] == n
	if unchanged || rechecked {
		return DutyNone
	}
	return DutyCatchUp
}

const RetryingChats = "retrying_chats"

const StampKey = "legacy-files"

type Recorded struct {
	Marked func(key string) (tally.Counts, bool)
	Noted  func(key string) (tally.Note, bool)
}
