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
	waiting [streams]*backlog
	news    chan struct{}
	ended   chan struct{}
	done    chan struct{}
	release sync.Once
	readers [streams]*os.File
	writers [streams]*os.File
}

func newOutput(
	log *slog.Logger,
	childBuffer int,
) (
	out *output,
	err error,
) {
	out = &output{
		log:   log,
		news:  make(chan struct{}, 1),
		ended: make(chan struct{}),
		done:  make(chan struct{}),
	}
	for index := range streams {
		out.waiting[index] = newBacklog(childBuffer / streams)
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
		close(o.ended)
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
	for {
		data = o.waiting[source].add(data)
		signal(o.news)
		if len(data) == 0 {
			return true
		}
		select {
		case <-o.waiting[source].room:
		case <-o.done:
			return false
		}
	}
}

func (o *output) take() (
	chunk stream.Chunk,
	found bool,
) {
	for source, waiting := range o.waiting {
		if piece := waiting.take(); len(piece) > 0 {
			return stream.Chunk{Stream: stream.Source(source), Data: piece}, true
		}
	}
	return stream.Chunk{}, false
}

func (o *output) over() bool {
	select {
	case <-o.ended:
		return true
	default:
		return false
	}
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
