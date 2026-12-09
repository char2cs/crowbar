package lifecycle

type SpawnAttachmentText interface {
	Materialize(
		home string,
		threadID string,
		text string,
	) string
}
