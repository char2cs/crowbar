package brush

import (
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

const (
	StatusQuery  = "\x1b[5n"
	StatusReport = "\x1b[?0n"
)

type stroke struct {
	text  string
	taken chan struct{}
}

type Brush struct {
	show   func(text string)
	cuts   *fake.Pieces
	mutex  sync.Mutex
	frames uint64
	again  string
	queue  []stroke
	drying *stroke
	ended  bool
}

func New(
	show func(text string),
	cuts *fake.Pieces,
) *Brush {
	return &Brush{show: show, cuts: cuts}
}

func (b *Brush) Paint(
	frame string,
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.again = ""
	b.draw(frame)
	b.advance()
}

func (b *Brush) Redraw(
	frame string,
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.again = frame
	if b.cuts == nil || !b.cuts.Redraws {
		b.again = ""
		b.draw(frame)
	}
	b.advance()
}

func (b *Brush) draw(
	frame string,
) {
	b.frames++
	b.queue = append(b.queue, strokesOf(cutUp(frame, b.frames, b.cuts))...)
}

func strokesOf(
	pieces []string,
) (strokes []stroke) {
	strokes = make([]stroke, 0, len(pieces))
	drawn := ""
	for index, piece := range pieces {
		drawn += piece
		next := stroke{text: piece}
		if index < len(pieces)-1 && complete(drawn) {
			next = stroke{text: piece + StatusQuery, taken: make(chan struct{})}
		}
		strokes = append(strokes, next)
	}
	return strokes
}

func (b *Brush) Settle() (taken <-chan struct{}) {
	last := stroke{text: StatusQuery, taken: make(chan struct{})}
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.queue = append(b.queue, last)
	b.advance()
	return last.taken
}

func (b *Brush) Answer() {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.dry()
	b.advance()
}

func (b *Brush) End() {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.ended = true
	b.dry()
	b.advance()
}

func (b *Brush) dry() {
	if b.drying != nil {
		close(b.drying.taken)
		b.drying = nil
	}
}

func (b *Brush) advance() {
	b.paintQueued()
	repeats := b.again != "" && !b.ended
	if b.drying != nil || !repeats {
		return
	}
	b.draw(b.again)
	b.queue = append(b.queue, stroke{text: StatusQuery, taken: make(chan struct{})})
	b.paintQueued()
}

func (b *Brush) paintQueued() {
	for b.drying == nil && len(b.queue) > 0 {
		next := b.queue[0]
		b.queue = b.queue[1:]
		b.show(next.text)
		if next.taken != nil {
			b.drying = &next
		}
		if b.ended {
			b.dry()
		}
	}
}
