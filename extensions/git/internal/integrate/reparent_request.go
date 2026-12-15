package integrate

type ReparentRequest struct {
	Space          string
	Key            string
	ToOwnedKey     string
	IdempotencyKey string
}
