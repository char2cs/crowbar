package process

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"
)

const (
	readSize = 32 << 10
	streams  = 2
)

type output struct {
	log     *slog.Logger
	chunks  chan stream.Chunk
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
		chunks: make(chan stream.Chunk, max(childBuffer/readSize-streams, 1)),
		done:   make(chan struct{}),
		room:   callOutput,
	}
	for index := range streams {
		out.readers[index], out.writers[index], err = os.Pipe()
		if err != nil {
			out.shut(out.readers[:index]...)
			out.shut(out.writers[:index]...)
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
	for index := range streams {
		go o.pump(stream.Source(index), &group)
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
	source stream.Source,
	group *sync.WaitGroup,
) {
	defer group.Done()
	defer o.shut(o.readers[source])
	buf := make([]byte, readSize)
	for {
		size, err := o.readers[source].Read(buf)
		if size > 0 && !o.deliver(source, buf[:size]) {
			return
		}
		if err != nil {
			return
		}
	}
}

func (o *output) deliver(
	source stream.Source,
	data []byte,
) (
	open bool,
) {
	allowed, truncated := o.admit(len(data))
	if allowed == 0 && !truncated {
		return true
	}
	chunk := stream.Chunk{Stream: source, Data: append([]byte(nil), data[:allowed]...), Truncated: truncated}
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
