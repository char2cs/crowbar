package deadletter

const (
	reasonUnknownRunner = "unknown_runner"
	reasonUnknownChat   = "unknown_chat"
	ReasonForeign       = "foreign_conversation"
	ReasonNotRecorded   = "not_recorded"
	reasonUnmappable    = "unmappable"
	reasonNoDescriptor  = "no_descriptor"
	ReasonWriteFailed   = "write_failed"
	reasonSenderGone    = "sender_gone"
)

func refusalReasons() []string {
	return []string{reasonUnknownRunner, reasonUnknownChat, reasonUnmappable, reasonNoDescriptor, ReasonWriteFailed}
}
