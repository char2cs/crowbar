package event

type EntityKind string

const (
	KindOperation    EntityKind = "operation"
	KindReviewThread EntityKind = "review_thread"
	KindProject      EntityKind = "project"
	KindRepo         EntityKind = "repo"
	KindWorkspace    EntityKind = "workspace"
	KindChatEntity   EntityKind = "chat"
	KindFolder       EntityKind = "folder"
	KindTelemetry    EntityKind = "telemetry"
	KindPresence     EntityKind = "presence"
)
