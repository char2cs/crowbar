package wire

type EntityKind string

const (
	KindOperation  EntityKind = "operation"
	KindChatEntity EntityKind = "chat"
	KindSpace      EntityKind = "space"
	KindThread     EntityKind = "thread"
	KindFolder     EntityKind = "folder"
	KindTelemetry  EntityKind = "telemetry"
	KindPresence   EntityKind = "presence"
)
