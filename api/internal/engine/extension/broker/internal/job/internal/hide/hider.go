package hide

import (
	"fmt"
	"io"
)

const mask = "***"

type hider struct {
	patterns []pattern
	starts   [256]bool
	next     io.Writer
	held     []byte
	closed   bool
}

func newHider(
	patterns []pattern,
	next io.Writer,
) (
	built *hider,
) {
	built = &hider{patterns: patterns, next: next}
	for _, each := range patterns {
		built.starts[each[0]] = true
		built.starts[escapeSign] = true
		built.starts[spaceSign] = built.starts[spaceSign] || each[0] == ' '
	}
	return built
}

func (h *hider) Write(
	data []byte,
) (
	written int,
	err error,
) {
	h.held = append(h.held, data...)
	if err = h.flush(); err != nil {
		return 0, err
	}
	return len(data), nil
}

func (h *hider) Close() (err error) {
	h.closed = true
	return h.flush()
}

func (h *hider) flush() (err error) {
	done, at := 0, 0
	for at < len(h.held) {
		end, waiting := h.covered(at)
		if waiting {
			break
		}
		if end == at {
			at++
			continue
		}
		if err = h.emit(h.held[done:at], []byte(mask)); err != nil {
			return err
		}
		done, at = end, end
	}
	if err = h.emit(h.held[done:at]); err != nil {
		return err
	}
	h.held = append(h.held[:0], h.held[at:]...)
	return nil
}

func (h *hider) covered(
	at int,
) (
	end int,
	waiting bool,
) {
	end = at
	for index := at; index == at || index < end; index++ {
		longest, open := h.longest(h.held[index:])
		stillComing := open && !h.closed
		if stillComing {
			return at, true
		}
		if longest > 0 {
			end = max(end, index+longest)
		}
	}
	return end, false
}

func (h *hider) longest(
	data []byte,
) (
	length int,
	open bool,
) {
	if !h.starts[data[0]] {
		return 0, false
	}
	for _, each := range h.patterns {
		size, state := each.at(data)
		open = open || state == partial
		if state == present {
			length = max(length, size)
		}
	}
	return length, open
}

func (h *hider) emit(
	pieces ...[]byte,
) (
	err error,
) {
	for _, piece := range pieces {
		if len(piece) == 0 {
			continue
		}
		if _, err = h.next.Write(piece); err != nil {
			return fmt.Errorf("hide: write: %w", err)
		}
	}
	return nil
}
