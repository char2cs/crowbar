package program

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"syscall"
)

const (
	pipeCount          = 2
	roundsToCatchForks = 2
	possibleSays       = 6
)

type pipes struct {
	input  [2]*os.File
	output [2]*os.File
	log    [2]*os.File
}

func openPipes() (
	opened pipes,
	err error,
) {
	for _, each := range []*[2]*os.File{&opened.input, &opened.output, &opened.log} {
		each[0], each[1], err = os.Pipe()
		if err != nil {
			return pipes{}, errors.Join(fmt.Errorf("job: open pipe: %w", err), opened.close())
		}
	}
	return opened, nil
}

func (p pipes) pump(
	streams Streams,
	broke chan<- error,
	drained chan<- struct{},
) {
	go feed(p.input[1], streams.Input, broke)
	var group sync.WaitGroup
	group.Add(pipeCount)
	go carry(streams.Output, p.output[0], broke, &group)
	go carry(streams.Log, p.log[0], broke, &group)
	go func() {
		group.Wait()
		close(drained)
	}()
}

func (p pipes) handOver() (err error) {
	return shut(p.input[0], p.output[1], p.log[1])
}

func (p pipes) abandon() (err error) {
	return shut(p.output[0], p.log[0])
}

func (p pipes) close() (err error) {
	return shut(p.input[0], p.input[1], p.output[0], p.output[1], p.log[0], p.log[1])
}

func feed(
	to *os.File,
	stdin []byte,
	broke chan<- error,
) {
	_, err := io.Copy(to, bytes.NewReader(stdin))
	unread := errors.Is(err, syscall.EPIPE) || errors.Is(err, os.ErrClosed)
	if err != nil && !unread {
		broke <- fmt.Errorf("job: standard input: %w", err)
	}
	if err = shut(to); err != nil {
		broke <- err
	}
}

func carry(
	to io.Writer,
	from *os.File,
	broke chan<- error,
	group *sync.WaitGroup,
) {
	defer group.Done()
	_, err := io.Copy(to, from)
	if err == nil || errors.Is(err, os.ErrClosed) {
		return
	}
	broke <- fmt.Errorf("job: keep what it printed: %w", err)
	if _, err = io.Copy(io.Discard, from); err != nil && !errors.Is(err, os.ErrClosed) {
		broke <- fmt.Errorf("job: drain: %w", err)
	}
}

func shut(
	files ...*os.File,
) (
	err error,
) {
	for _, file := range files {
		if file == nil {
			continue
		}
		closed := file.Close()
		if closed != nil && !errors.Is(closed, os.ErrClosed) {
			err = errors.Join(err, fmt.Errorf("job: close pipe: %w", closed))
		}
	}
	return err
}
