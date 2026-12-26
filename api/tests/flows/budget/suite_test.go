package budget_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget"
	"github.com/char2cs/crowbar/api/tests/flows/budget/activation"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/process"
	"github.com/char2cs/crowbar/api/tests/flows/budget/shown"
	"github.com/char2cs/crowbar/api/tests/flows/budget/sidebar"
	"github.com/char2cs/crowbar/api/tests/flows/budget/thread"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

const (
	runDeadline = 45 * time.Minute
	module      = "../../.."
)

func probes(
	config limit.Config,
	root string,
) []budget.Probe {
	return []budget.Probe{
		process.NewProbe(config, root),
		activation.NewProbe(config, root),
		shown.NewProbe(config, root, shell.NewLauncher(shell.ConfigFromEnv(os.Getenv, config.Binary, engine.DefaultTimeouts()))),
		thread.NewProbe(config, root),
		sidebar.NewProbe(config, root),
	}
}

func TestEveryRowIsChecked(t *testing.T) {
	unchecked, err := budget.NewSuite(limit.Rows(), module, probes(limit.Config{}, "")...).Unchecked()
	require.NoError(t, err)
	require.Empty(t, unchecked)
}

type fixedProbe struct {
	verdicts []limit.Verdict
	err      error
}

func (p fixedProbe) Rows() (
	rows []limit.Row,
) {
	for _, verdict := range p.verdicts {
		rows = append(rows, verdict.Row)
	}
	return rows
}

func (p fixedProbe) Measure(
	context.Context,
) (
	[]limit.Verdict,
	error,
) {
	return p.verdicts, p.err
}

func named(
	pkg string,
	test string,
) limit.Row {
	return limit.Row{Name: test, Package: pkg, Test: test}
}

func TestSuiteNamesTheRowsNothingChecks(t *testing.T) {
	rows := []limit.Row{
		limit.ColdStart(),
		limit.PromptOverhead(),
		named("./tests/flows/budget", "TestEveryRowIsChecked"),
		named("./tests/flows/budget", "TestNoSuchThing"),
		named("./no/such/package", "TestEveryRowIsChecked"),
	}
	measured := fixedProbe{verdicts: []limit.Verdict{{Row: limit.ColdStart()}}}
	unchecked, err := budget.NewSuite(rows, module, measured).Unchecked()
	require.NoError(t, err)
	require.Equal(t, []string{"prompt overhead", "TestNoSuchThing", "TestEveryRowIsChecked"}, unchecked)
}

func TestSuiteReportsEveryRow(t *testing.T) {
	boom := errors.New("boom")
	held := limit.Sized(limit.GitActive(), 1, "")
	rows := []limit.Row{limit.GitActive(), limit.ColdStart()}
	verdicts, err := budget.NewSuite(rows, module, fixedProbe{verdicts: []limit.Verdict{held}, err: boom}).Run(context.Background())
	require.ErrorIs(t, err, boom)
	require.Len(t, verdicts, len(rows))
	require.NoError(t, verdicts[0].Err())
	require.ErrorContains(t, verdicts[1].Err(), "no probe reported this row")
}

func TestBudgets(t *testing.T) {
	config, err := limit.ConfigFromEnv(os.Getenv)
	if errors.Is(err, limit.ErrNotDedicated) {
		t.Skipf("budgets run against a built crowbar on a dedicated runner: %v", err)
	}
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), runDeadline)
	defer cancel()
	verdicts, err := budget.NewSuite(limit.Rows(), module, probes(config, t.TempDir())...).Run(ctx)
	for _, verdict := range verdicts {
		t.Log(verdict.String())
	}
	for _, verdict := range verdicts {
		t.Run(verdict.Row.Name, func(t *testing.T) {
			require.NoError(t, verdict.Err())
		})
	}
	require.NoError(t, err)
}

func stubTools(
	t *testing.T,
	record string,
) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"make", "bun", "Xvfb", "xfwm4", "xprop", "dbus-daemon", "xwd"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700))
	}
	golang := "#!/bin/sh\n[ \"$1\" = test ] && env >" + record + "\nexit 0\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go"), []byte(golang), 0o700))
	return dir
}

func requireExported(
	t *testing.T,
	written string,
	names []string,
) {
	t.Helper()
	for _, name := range names {
		require.Contains(t, written, "CROWBAR_FLOWS_"+name)
	}
}

func TestTheBudgetRunSetsUpTheDesktopAppItIsGiven(t *testing.T) {
	const unmeasured = "'action to chat shown' was NOT measured"
	tests := []struct {
		name       string
		app        string
		set        []string
		unmeasured bool
	}{
		{"without an app binary", "", nil, true},
		{"with an app binary", "/opt/app/crowbar", []string{"SHELL=/opt/app/crowbar", "XVFB=", "WM=", "XPROP=", "DBUS=", "XWD=", "PANES_DIR="}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			record := filepath.Join(t.TempDir(), "env")
			run := exec.CommandContext(t.Context(), "bash", "../run/budgets.sh", "engine", "package", tc.app)
			run.Env = []string{"PATH=" + stubTools(t, record) + ":/usr/bin:/bin", "HOME=" + t.TempDir(), "FLOWS_OUT=" + t.TempDir()}

			out, err := run.CombinedOutput()

			require.NoError(t, err, string(out))
			written, err := os.ReadFile(record)
			require.NoError(t, err)
			requireExported(t, string(written), tc.set)
			require.Equal(t, tc.app != "", strings.Contains(string(written), "CROWBAR_FLOWS_SHELL="))
			require.Equal(t, tc.unmeasured, strings.Contains(string(out), unmeasured))
		})
	}
}
