package conform

import (
	"os"
	"time"
)

const (
	defaultBootWindow   = 8 * time.Second
	defaultResumeWindow = 30 * time.Second
	defaultTurnTimeout  = 3 * time.Minute
	defaultServeWindow  = 20 * time.Second
	defaultPrompt       = "Reply with the single word: ok"
)

type LiveOptions struct {
	Cwd          string
	Turn         bool
	Prompt       string
	BootWindow   time.Duration
	ResumeWindow time.Duration
	TurnTimeout  time.Duration
	ServeWindow  time.Duration
	Env          []string
}

func (o LiveOptions) withDefaults() LiveOptions {
	o.BootWindow = orDuration(o.BootWindow, defaultBootWindow)
	o.ResumeWindow = orDuration(o.ResumeWindow, defaultResumeWindow)
	o.TurnTimeout = orDuration(o.TurnTimeout, defaultTurnTimeout)
	o.ServeWindow = orDuration(o.ServeWindow, defaultServeWindow)
	if o.Prompt == "" {
		o.Prompt = defaultPrompt
	}
	if o.Env == nil {
		o.Env = os.Environ()
	}
	return o
}

func orDuration(
	value time.Duration,
	fallback time.Duration,
) time.Duration {
	if value == 0 {
		return fallback
	}
	return value
}
