package marker

import "slices"

const (
	SessionChanged    = "session_changed"
	SessionConflict   = "session_conflict"
	DeadLetter        = "dead_letter"
	CompactionStarted = "compaction_started"
	CompactionEnded   = "compaction_ended"
	Stopped           = "stopped"
	ProviderSwitched  = "provider_switched"
	ModelChanged      = "model_changed"
	EffortChanged     = "effort_changed"
	Notification      = "notification"
	Warning           = "warning"
	Unreadable        = "legacy_unreadable"
	FromRecord        = "from_record"
)

func IsKind(kind string) bool {
	return slices.Contains([]string{
		SessionChanged, SessionConflict, DeadLetter, CompactionStarted, CompactionEnded,
		Stopped, ProviderSwitched, ModelChanged, EffortChanged, Notification, Warning,
		Unreadable, FromRecord,
	}, kind)
}
