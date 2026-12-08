package conform

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLiveOptions_WithDefaultsFillsOnlyWhatIsUnset(t *testing.T) {
	filled := LiveOptions{}.withDefaults()

	assert.Equal(t, defaultBootWindow, filled.BootWindow)
	assert.Equal(t, defaultResumeWindow, filled.ResumeWindow)
	assert.Equal(t, defaultTurnTimeout, filled.TurnTimeout)
	assert.Equal(t, defaultServeWindow, filled.ServeWindow)
	assert.Equal(t, defaultPrompt, filled.Prompt)
	assert.NotNil(t, filled.Env)
}

func TestLiveOptions_WithDefaultsKeepsWhatTheCallerSet(t *testing.T) {
	set := LiveOptions{
		BootWindow:   time.Second,
		ResumeWindow: 2 * time.Second,
		TurnTimeout:  3 * time.Second,
		ServeWindow:  4 * time.Second,
		Prompt:       "hi",
		Env:          []string{"A=1"},
		Cwd:          "/work",
		Turn:         true,
	}

	assert.Equal(t, set, set.withDefaults())
}

func TestLiveOptions_AnEmptyButNonNilEnvIsKept(t *testing.T) {
	filled := LiveOptions{Env: []string{}}.withDefaults()

	assert.Empty(t, filled.Env)
}
