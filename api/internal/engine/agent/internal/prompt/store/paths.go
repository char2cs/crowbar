package store

type Paths interface {
	AttachmentsDir(
		crowbarHome string,
		threadID string,
	) string
}
