package extensionlife

type Queue struct {
	files     QueueFiles
	settler   QueueSettler
	installer QueueInstaller
	records   QueueRecords
	failures  QueueFailures
	changes   QueueChanges
}

func NewQueue(
	files QueueFiles,
	settler QueueSettler,
	installer QueueInstaller,
	records QueueRecords,
	failures QueueFailures,
	changes QueueChanges,
) *Queue {
	return &Queue{
		files:     files,
		settler:   settler,
		installer: installer,
		records:   records,
		failures:  failures,
		changes:   changes,
	}
}
