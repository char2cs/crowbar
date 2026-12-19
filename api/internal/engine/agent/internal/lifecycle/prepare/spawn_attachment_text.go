package prepare

type SpawnAttachmentText interface {
	Materialize(
		home string,
		threadID string,
		text string,
	) string
}
