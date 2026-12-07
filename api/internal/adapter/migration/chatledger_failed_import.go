package migration

type chatledgerFailedImport struct {
	chatID string
	n      int64
	err    error
}
