package port

type Paths interface {
	AttachmentsDir(
		crowbarHome string,
		threadID string,
	) string
	RelayDir(
		crowbarHome string,
		threadID string,
	) string
	RunnerDir(
		crowbarHome string,
		threadID string,
		runnerID string,
		provider string,
	) string
}
