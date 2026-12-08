package transcript

const (
	reasonUnknownRunner = "unknown_runner"
	reasonUnknownChat   = "unknown_chat"
	reasonForeign       = "foreign_conversation"
	reasonNotRecorded   = "not_recorded"
	reasonUnmappable    = "unmappable"
	reasonNoDescriptor  = "no_descriptor"
	reasonWriteFailed   = "write_failed"
	reasonSenderGone    = "sender_gone"
)

func refusalReasons() []string {
	return []string{reasonUnknownRunner, reasonUnknownChat, reasonUnmappable, reasonNoDescriptor, reasonWriteFailed}
}
