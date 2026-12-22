package conform_test

import (
	"cmp"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

const (
	bootWindow        = 3 * time.Second
	resumeWindow      = 3 * time.Second
	serveWindow       = 3 * time.Second
	defaultTurnWindow = 10 * time.Second
	fakePrompt        = "hello fake"
)

type Scenario struct {
	Descriptor string
	Transcript string
	Turn       bool
	TurnWindow time.Duration
	Edit       func(string) string
}

func Run(
	t *testing.T,
	run Scenario,
) live.Result {
	t.Helper()
	t.Parallel()
	bin, err := os.Executable()
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(fixtureDir(), run.Descriptor))
	require.NoError(t, err)
	doc := strings.ReplaceAll(string(raw), "BIN", bin)
	if run.Edit != nil {
		doc = run.Edit(doc)
	}
	script, err := filepath.Abs(filepath.Join(fixtureDir(), "transcripts", run.Transcript+".yaml"))
	require.NoError(t, err)
	turnWindow := cmp.Or(run.TurnWindow, defaultTurnWindow)
	return conform.Conform(t.Context(), Factory{}, []byte(doc), live.Options{
		Turn:         run.Turn,
		Prompt:       fakePrompt,
		BootWindow:   bootWindow,
		ResumeWindow: resumeWindow,
		TurnTimeout:  turnWindow,
		ServeWindow:  serveWindow,
		Env:          append(os.Environ(), scriptEnv+"="+script, homeEnv+"="+t.TempDir()),
	}, svgicon.NewValidator())
}

func Statuses(report live.Result) (byName map[string]step.Status) {
	byName = map[string]step.Status{}
	for _, step := range report.Steps {
		byName[step.Name] = step.Status
	}
	return byName
}

func StepNamed(
	t *testing.T,
	report live.Result,
	name string,
) step.Outcome {
	t.Helper()
	index := slices.IndexFunc(report.Steps, func(step step.Outcome) bool { return step.Name == name })
	require.GreaterOrEqual(t, index, 0, "no %s step in %+v", name, report.Steps)
	return report.Steps[index]
}

func fixtureDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fakecli")
}
