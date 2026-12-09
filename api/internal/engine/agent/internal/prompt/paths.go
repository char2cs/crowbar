package prompt

type Paths interface {
	AttachmentsDir(
		crowbarHome string,
		threadID string,
	) string
}
