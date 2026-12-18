package process

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"regexp"
	"sync"
	"time"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Process struct {
	runner  *Runner
	spec    brokermodel.Spec
	cmd     *exec.Cmd
	out     *output
	started time.Time
	cancel  context.CancelCauseFunc
	exited  chan struct{}
	stopped chan struct{}
	code    int
	cause   error
}

func newProcess(
	runner *Runner,
	spec brokermodel.Spec,
	cmd *exec.Cmd,
	out *output,
	cancel context.CancelCauseFunc,
) (
	proc *Process,
) {
	return &Process{
		runner:  runner,
		spec:    spec,
		cmd:     cmd,
		out:     out,
		started: time.Now(),
		cancel:  cancel,
		exited:  make(chan struct{}),
		stopped: make(chan struct{}),
	}
}

func (p *Process) Read(
	ctx context.Context,
) (
	chunk brokermodel.OutputChunk,
	err error,
) {
	select {
	case <-p.stopped:
		return brokermodel.OutputChunk{}, p.cause
	default:
	}
	select {
	case next, open := <-p.out.chunks:
		if open {
			return next, nil
		}
		return brokermodel.OutputChunk{}, p.finished()
	case <-p.stopped:
		return brokermodel.OutputChunk{}, p.cause
	case <-ctx.Done():
		return brokermodel.OutputChunk{}, fmt.Errorf("process: read: %w", ctx.Err())
	}
}

func (p *Process) Wait(
	ctx context.Context,
) (
	code int,
	err error,
) {
	select {
	case <-p.exited:
	case <-p.stopped:
	case <-ctx.Done():
		return 0, fmt.Errorf("process: wait: %w", ctx.Err())
	}
	select {
	case <-p.stopped:
		return 0, p.cause
	default:
		return p.code, nil
	}
}

func (p *Process) Drop() {
	p.cancel(model.ErrCancelled)
	p.out.close()
	<-p.exited
}

func (p *Process) finished() (err error) {
	select {
	case <-p.stopped:
		return p.cause
	default:
		return io.EOF
	}
}

func (p *Process) reap() {
	err := p.cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		p.runner.log.Warn("process: wait", slog.Any("err", err))
	}
	p.code = p.cmd.ProcessState.ExitCode()
	close(p.exited)
	p.cancel(nil)
	p.runner.forget(p)
	p.runner.untrack(p)
	p.runner.slots.release(p.spec.Owner)
	p.runner.record(p)
}

func (p *Process) watch(
	runCtx context.Context,
) {
	select {
	case <-p.exited:
		return
	case <-runCtx.Done():
	}
	select {
	case <-p.exited:
		return
	default:
	}
	p.cause = interruption(context.Cause(runCtx))
	close(p.stopped)
	p.out.close()
	p.runner.terminate(p.cmd.Process.Pid, p.exited)
}

func interruption(
	cause error,
) (
	err error,
) {
	if errors.Is(cause, context.DeadlineExceeded) {
		return model.ErrTimeout
	}
	return model.ErrCancelled
}

func (r *Runner) record(
	proc *Process,
) {
	spec := proc.spec
	r.log.Info("process.run",
		slog.String("program", spec.Program),
		slog.String("template", spec.Template),
		slog.Int("args", len(spec.Args)),
		slog.Any("arguments", r.redactor.redact(spec.Args)),
		slog.String("cwd", spec.Dir),
		slog.Int("exit", proc.code),
		slog.Duration("duration", time.Since(proc.started)),
		slog.String("trace", spec.TraceID.String()),
	)
}

func (r *Runner) forget(
	proc *Process,
) {
	err := r.records.remove(proc.cmd.Process.Pid)
	if err != nil {
		r.log.Warn("process: record", slog.Any("err", err))
	}
}

const (
	readSize = 32 << 10
	streams  = 2
)

type output struct {
	log     *slog.Logger
	chunks  chan brokermodel.OutputChunk
	done    chan struct{}
	release sync.Once
	readers [streams]*os.File
	writers [streams]*os.File
	mu      sync.Mutex
	room    int
	cut     bool
}

func newOutput(
	log *slog.Logger,
	childBuffer int,
	callOutput int,
) (
	out *output,
	err error,
) {
	out = &output{
		log:    log,
		chunks: make(chan brokermodel.OutputChunk, max(childBuffer/readSize-streams, 1)),
		done:   make(chan struct{}),
		room:   callOutput,
	}
	for stream := range streams {
		out.readers[stream], out.writers[stream], err = os.Pipe()
		if err != nil {
			out.shut(out.readers[:stream]...)
			out.shut(out.writers[:stream]...)
			return nil, fmt.Errorf("process: open output pipe: %w", err)
		}
	}
	return out, nil
}

func (o *output) discard() {
	o.shut(o.readers[:]...)
	o.shut(o.writers[:]...)
}

func (o *output) handOver() {
	o.shut(o.writers[:]...)
}

func (o *output) run() {
	var group sync.WaitGroup
	group.Add(streams)
	for stream := range streams {
		go o.pump(brokermodel.OutputStream(stream), &group)
	}
	go func() {
		group.Wait()
		close(o.chunks)
	}()
}

func (o *output) close() {
	o.release.Do(func() { close(o.done) })
}

func (o *output) pump(
	stream brokermodel.OutputStream,
	group *sync.WaitGroup,
) {
	defer group.Done()
	defer o.shut(o.readers[stream])
	buf := make([]byte, readSize)
	for {
		size, err := o.readers[stream].Read(buf)
		if size > 0 && !o.deliver(stream, buf[:size]) {
			return
		}
		if err != nil {
			return
		}
	}
}

func (o *output) deliver(
	stream brokermodel.OutputStream,
	data []byte,
) (
	open bool,
) {
	allowed, truncated := o.admit(len(data))
	if allowed == 0 && !truncated {
		return true
	}
	chunk := brokermodel.OutputChunk{Stream: stream, Data: append([]byte(nil), data[:allowed]...), Truncated: truncated}
	select {
	case o.chunks <- chunk:
		return true
	case <-o.done:
		return false
	}
}

func (o *output) admit(
	size int,
) (
	allowed int,
	truncated bool,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.cut {
		return 0, false
	}
	if size <= o.room {
		o.room -= size
		return size, false
	}
	allowed = o.room
	o.room = 0
	o.cut = true
	return allowed, true
}

func (o *output) shut(
	files ...*os.File,
) {
	for _, file := range files {
		err := file.Close()
		if err != nil && !errors.Is(err, os.ErrClosed) {
			o.log.Warn("process: close output pipe", slog.Any("err", err))
		}
	}
}

const masked = "***"

func secretRules() (rules [][2]string) {
	return [][2]string{
		{`(?i)(authorization[:=]\s*).+$`, "${1}" + masked},
		{`(?i)([a-z][a-z0-9+.-]*://)[^/\s@]*:[^/\s@]*@`, "${1}" + masked + "@"},
		{`(?i)((?:token|password|passwd|secret|api-?key)[=:])\S+`, "${1}" + masked},
		{`\b(?:gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|glpat-[A-Za-z0-9_-]{20,}|xox[baprs]-[A-Za-z0-9-]{10,}|sk-[A-Za-z0-9]{20,})`, masked},
	}
}

type processRedactor struct {
	patterns     []*regexp.Regexp
	replacements []string
}

func newRedactor() (
	redactor processRedactor,
	err error,
) {
	for _, rule := range secretRules() {
		pattern, compileErr := regexp.Compile(rule[0])
		if compileErr != nil {
			return processRedactor{}, fmt.Errorf("process: compile secret pattern: %w", compileErr)
		}
		redactor.patterns = append(redactor.patterns, pattern)
		redactor.replacements = append(redactor.replacements, rule[1])
	}
	return redactor, nil
}

func (r processRedactor) redact(
	args []string,
) (
	safe []string,
) {
	safe = make([]string, len(args))
	for index, arg := range args {
		safe[index] = r.mask(arg)
	}
	return safe
}

func (r processRedactor) mask(
	arg string,
) (
	safe string,
) {
	safe = arg
	for index, pattern := range r.patterns {
		safe = pattern.ReplaceAllString(safe, r.replacements[index])
	}
	return safe
}
