package invocation

type Call struct {
	HostID          string
	SpaceID         string
	SpaceRoot       string
	FolderID        string
	FolderKey       string
	ThreadID        string
	Origin          Origin
	Caller          string
	DeadlineMS      uint64
	TraceID         string
	IdempotencyKey  string
	Params          map[string]string
	PendingThreadID string
	RetryState      string
	Consent         Consent
	OwnedFolder     string
	CWD             string
	RetryOf         string
}
