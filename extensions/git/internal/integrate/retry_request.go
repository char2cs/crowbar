package integrate

type RetryRequest struct {
	Space          string
	Key            string
	RetryState     string
	IdempotencyKey string
}
