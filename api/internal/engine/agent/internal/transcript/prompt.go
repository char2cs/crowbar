package transcript

import (
	"time"
)

type Prompt struct {
	RequestID, TurnID, Text, Dispatch, Delivery, RunnerID string
	Status                                                PromptStatus
	Consumed                                              bool
	Reason                                                string
	At                                                    time.Time
}
