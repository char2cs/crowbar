package apiwire

type Origin func() func(sessionID string)
