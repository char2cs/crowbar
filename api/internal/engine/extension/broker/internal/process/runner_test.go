package process_test

import (
	"context"
	"testing"
	"time"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type outputCase struct {
	name       string
	script     string
	stdin      string
	wantStdout string
	wantStderr string
	wantCode   int
}

func checkOutput(
	t *testing.T,
	tt outputCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, tt.script)
	spec.Stdin = []byte(tt.stdin)
	proc := fx.run(t, spec)
	got := collect(t, proc)
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Equal(t, tt.wantStdout, got.stdout)
	require.Equal(t, tt.wantStderr, got.stderr)
	require.Equal(t, tt.wantCode, code)
}

func TestRunOutputAndExit(t *testing.T) {
	tests := []outputCase{
		{name: "both streams", script: `echo out; echo err >&2; exit 3`, wantStdout: "out\n", wantStderr: "err\n", wantCode: 3},
		{name: "stdin from the call", script: `cat`, stdin: "piped", wantStdout: "piped"},
		{name: "empty stdin", script: `cat; echo end`, wantStdout: "end\n"},
		{name: "no output", script: `exit 0`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkOutput(t, tt) })
	}
}

func TestRunRejectsInvalidSpecs(t *testing.T) {
	fx := newFixture(t, testLimits())
	tests := []struct {
		name   string
		mutate func(spec *brokermodel.Spec)
	}{
		{name: "nul in argument", mutate: func(spec *brokermodel.Spec) { spec.Args = append(spec.Args, "a\x00b") }},
		{name: "nul in program", mutate: func(spec *brokermodel.Spec) { spec.Program = "s\x00h" }},
		{name: "nul in variable", mutate: func(spec *brokermodel.Spec) { spec.Env = []string{"A=\x00"} }},
		{name: "negative timeout", mutate: func(spec *brokermodel.Spec) { spec.Timeout = -time.Second }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := fx.shell(ownerA, `exit 0`)
			tt.mutate(&spec)
			_, err := fx.runner.Run(context.Background(), spec)
			require.ErrorIs(t, err, fault.ErrInvalid)
		})
	}
}

func FuzzRunArguments(f *testing.F) {
	for _, seed := range []string{"", "plain", "-c", "a b", "--token=abc", "\x00", "https://u:p@h/x", "é\n"} {
		f.Add(seed)
	}
	f.Fuzz(runWithArgument)
}

func runWithArgument(
	t *testing.T,
	arg string,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	proc, err := fx.runner.Run(context.Background(), fx.shell(ownerA, `exit 0`, arg))
	if err != nil {
		return
	}
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
	proc.Drop()
}
