package crash

const (
	FactExtensionChanged = "extension.changed"
	factFolderCreated    = "folder.created"
	FactFolderChanged    = "folder.changed"
	FactFolderDeleted    = "folder.deleted"
	factThreadCreated    = "thread.created"
	factThreadMoved      = "thread.moved"
	FactDecorations      = "decorations.changed"
	factOperation        = "operation.changed"
)

func WriteFacts() []string {
	return []string{
		FactExtensionChanged,
		factFolderCreated,
		FactFolderChanged,
		FactFolderDeleted,
		factThreadCreated,
		factThreadMoved,
		FactDecorations,
		factOperation,
	}
}
