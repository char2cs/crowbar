package commit

type IngestManual interface {
	Arm(
		chatID string,
	)
	Consume(
		chatID string,
	) bool
}
