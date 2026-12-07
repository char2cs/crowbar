package model

import "time"

const (
	BacklogRetention    = 7 * 24 * time.Hour
	BacklogMaxFacts     = 10000
	DeliveryAttempts    = 5
	DeliveryRetryFirst  = 1 * time.Second
	DeliveryRetrySecond = 5 * time.Second
	DeliveryRetryThird  = 30 * time.Second
	DeliveryRetryFourth = 5 * time.Minute
)
