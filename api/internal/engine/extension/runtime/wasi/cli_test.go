package wasi

import (
	"bytes"
	"context"
	"testing"

	"github.com/partite-ai/wacogo"
	"github.com/partite-ai/wacogo/wasi/cli/environment"
	"github.com/partite-ai/wacogo/wasi/cli/exit"
	"github.com/partite-ai/wacogo/wasi/cli/stderr"
	"github.com/partite-ai/wacogo/wasi/cli/stdin"
	"github.com/partite-ai/wacogo/wasi/cli/stdout"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstderr"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstdin"
	"github.com/partite-ai/wacogo/wasi/cli/terminalstdout"
)

const (
	writeAndFlush = "[method]output-stream.blocking-write-and-flush"
	readStream    = "[method]input-stream.read"
	readLimit     = 16
	exitCode      = 3
)

type cliHarness struct {
	cli    *cliProvider
	ioLink *ioProvider
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

type outputCase struct {
	name          string
	interfaceName string
	getter        string
	payload       string
	toStdout      bool
}

type emptyListCase struct {
	name     string
	function string
}

type terminalCase struct {
	name          string
	interfaceName string
	function      string
}

func newCliHarness(
	ctx context.Context,
	t *testing.T,
) (
	harness cliHarness,
) {
	t.Helper()
	engine := newTestEngine(ctx, t)
	ioLink, err := newIoProvider(ctx, engine)
	if err != nil {
		t.Fatalf("newIoProvider: %v", err)
	}
	harness = cliHarness{ioLink: ioLink, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
	harness.cli, err = newCliProvider(ctx, engine, ioLink, harness.stdout, harness.stderr)
	if err != nil {
		t.Fatalf("newCliProvider: %v", err)
	}
	t.Cleanup(func() { closeAll(ctx, t, harness.cli, ioLink) })
	return harness
}

func (harness cliHarness) call(
	ctx context.Context,
	t *testing.T,
	interfaceName string,
	function string,
	args ...wacogo.Val,
) (
	results []wacogo.Val,
	err error,
) {
	t.Helper()
	exported := harness.cli.instances[interfaceName].Core().ExportedFunc(function)
	if exported == nil {
		t.Fatalf("%s has no export %s", interfaceName, function)
	}
	return exported.Call(ctx, args...)
}

func (harness cliHarness) stream(
	ctx context.Context,
	t *testing.T,
	interfaceName string,
	getter string,
) (
	handle wacogo.Val,
) {
	t.Helper()
	results, err := harness.call(ctx, t, interfaceName, getter)
	if err != nil {
		t.Fatalf("%s.%s: %v", interfaceName, getter, err)
	}
	return results[0]
}

func bytesList(payload string) (list *wacogo.ValList) {
	list = &wacogo.ValList{}
	for _, b := range []byte(payload) {
		list.Append(wacogo.ValU8(b))
	}
	return list
}

func checkEmptyList(
	ctx context.Context,
	t *testing.T,
	harness cliHarness,
	tt emptyListCase,
) {
	t.Helper()
	results, err := harness.call(ctx, t, environment.InterfaceName, tt.function)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if got := firstResult[*wacogo.ValList](t, results).Len(); got != 0 {
		t.Fatalf("%s has %d entries, want 0", tt.function, got)
	}
}

func checkNoTerminal(
	ctx context.Context,
	t *testing.T,
	harness cliHarness,
	tt terminalCase,
) {
	t.Helper()
	results, err := harness.call(ctx, t, tt.interfaceName, tt.function)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if !firstResult[*wacogo.ValOption](t, results).IsNone() {
		t.Fatalf("%s is a terminal, want none", tt.name)
	}
}

func checkOutput(
	ctx context.Context,
	t *testing.T,
	tt outputCase,
) {
	t.Helper()
	harness := newCliHarness(ctx, t)
	handle := harness.stream(ctx, t, tt.interfaceName, tt.getter)
	write := harness.ioLink.streams.Core().ExportedFunc(writeAndFlush)
	if _, err := write.Call(ctx, handle, bytesList(tt.payload)); err != nil {
		t.Fatalf("write: %v", err)
	}
	landed, other := harness.stderr, harness.stdout
	if tt.toStdout {
		landed, other = harness.stdout, harness.stderr
	}
	if got := landed.String(); got != tt.payload {
		t.Fatalf("log = %q, want %q", got, tt.payload)
	}
	if got := other.Len(); got != 0 {
		t.Fatalf("other stream received %d bytes", got)
	}
}

func TestWasiCliEnvironmentIsEmpty(t *testing.T) {
	ctx := context.Background()
	harness := newCliHarness(ctx, t)
	tests := []emptyListCase{
		{name: "arguments", function: "get-arguments"},
		{name: "environment", function: "get-environment"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkEmptyList(ctx, t, harness, tt) })
	}
	results, err := harness.call(ctx, t, environment.InterfaceName, "initial-cwd")
	if err != nil {
		t.Fatalf("initial-cwd: %v", err)
	}
	if !firstResult[*wacogo.ValOption](t, results).IsNone() {
		t.Fatal("initial-cwd is set, want none")
	}
}

func TestWasiCliTerminalsAreAbsent(t *testing.T) {
	ctx := context.Background()
	harness := newCliHarness(ctx, t)
	tests := []terminalCase{
		{name: "stdin", interfaceName: terminalstdin.InterfaceName, function: "get-terminal-stdin"},
		{name: "stdout", interfaceName: terminalstdout.InterfaceName, function: "get-terminal-stdout"},
		{name: "stderr", interfaceName: terminalstderr.InterfaceName, function: "get-terminal-stderr"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkNoTerminal(ctx, t, harness, tt) })
	}
}

func TestWasiCliOutputLandsInTheLog(t *testing.T) {
	ctx := context.Background()
	tests := []outputCase{
		{
			name:          "stdout",
			interfaceName: stdout.InterfaceName,
			getter:        "get-stdout",
			payload:       "to stdout",
			toStdout:      true,
		},
		{
			name:          "stderr",
			interfaceName: stderr.InterfaceName,
			getter:        "get-stderr",
			payload:       "to stderr",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkOutput(ctx, t, tt) })
	}
}

func TestWasiCliStdinIsEmpty(t *testing.T) {
	ctx := context.Background()
	harness := newCliHarness(ctx, t)
	handle := harness.stream(ctx, t, stdin.InterfaceName, "get-stdin")
	read := harness.ioLink.streams.Core().ExportedFunc(readStream)
	results, err := read.Call(ctx, handle, wacogo.ValU64(readLimit))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	got := firstResult[*wacogo.ValResult](t, results)
	if !got.IsOk() {
		return
	}
	chunk, isList := got.Ok().(*wacogo.ValList)
	if !isList || chunk.Len() != 0 {
		t.Fatalf("stdin yielded data: %v", got.Ok())
	}
}

func TestWasiCliExitIsAnError(t *testing.T) {
	ctx := context.Background()
	harness := newCliHarness(ctx, t)
	_, err := harness.call(ctx, t, exit.InterfaceName, "exit-with-code", wacogo.ValU8(exitCode))
	if err == nil {
		t.Fatal("exit returned no error")
	}
}

func TestWasiCliImportsEveryInterface(t *testing.T) {
	ctx := context.Background()
	harness := newCliHarness(ctx, t)
	const wantImports = 10
	if got := len(harness.cli.Imports()); got != wantImports {
		t.Fatalf("len(Imports) = %d, want %d", got, wantImports)
	}
}
