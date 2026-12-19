package retry

type Request struct {
	Space          string
	Key            string
	RetryState     string
	IdempotencyKey string
}
