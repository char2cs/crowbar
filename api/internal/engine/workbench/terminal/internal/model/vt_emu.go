package model

import (
	"errors"
	"io"
	"log/slog"
	"sync/atomic"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/vt"
)

const responseBufferBytes = 512

type vtEmu struct {
	*vt.Emulator
	drainDone chan struct{}
	sink      atomic.Pointer[func(p []byte)]
}

func (v *vtEmu) Write(
	p []byte,
) {
	if _, err := v.Emulator.Write(p); err != nil {
		slog.Warn("terminal: emulator refused output", "err", err)
	}
}

func (v *vtEmu) drainResponses() {
	defer close(v.drainDone)
	buf := make([]byte, responseBufferBytes)
	for {
		n, err := v.Read(buf)
		v.deliver(buf[:n])
		if err != nil {
			return
		}
	}
}

func (v *vtEmu) deliver(
	chunk []byte,
) {
	sink := v.sink.Load()
	if len(chunk) == 0 || sink == nil {
		return
	}
	(*sink)(append([]byte(nil), chunk...))
}

func (v *vtEmu) SetResponseSink(f func(p []byte)) {
	if f == nil {
		v.sink.Store(nil)
		return
	}
	v.sink.Store(&f)
}

func (v *vtEmu) Close() {
	if pw, ok := v.InputPipe().(io.Closer); ok {
		v.closeInputPipe(pw)
	}
	<-v.drainDone
}

func (v *vtEmu) closeInputPipe(
	pw io.Closer,
) {
	if err := pw.Close(); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		slog.Warn("terminal: close emulator input pipe", "err", err)
	}
}

func (v *vtEmu) ScrollbackLine(
	y int,
) uv.Line {
	return v.Scrollback().Line(y)
}

func newVTEmu(
	cols int,
	rows int,
	callbacks vt.Callbacks,
	scrollbackLines int,
) (emu emulator) {
	inner := vt.NewEmulator(cols, rows)
	inner.SetCallbacks(callbacks)
	if scrollbackLines > 0 {
		inner.SetScrollbackSize(scrollbackLines)
	}
	emu = emulatorOf(startVTEmu(inner))
	return emu
}

func startVTEmu(
	inner *vt.Emulator,
) (started *vtEmu) {
	started = &vtEmu{Emulator: inner, drainDone: make(chan struct{})}
	go started.drainResponses()
	return started
}
