package frame

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func feed(
	frames ...Output,
) <-chan Output {
	ch := make(chan Output, len(frames))
	for _, f := range frames {
		ch <- f
	}
	close(ch)
	return ch
}

func TestCoalescer_Next(t *testing.T) {
	tests := []struct {
		name   string
		frames []Output
		want   []string
	}{
		{
			name:   "output frames merge into one payload",
			frames: []Output{{Data: []byte("a")}, {Data: []byte("b")}},
			want:   []string{"\x00ab"},
		},
		{
			name:   "a snapshot is delivered alone and tagged",
			frames: []Output{{Data: []byte("snap"), Snapshot: true}},
			want:   []string{"\x01snap"},
		},
		{
			name:   "a snapshot ends the merge and follows on its own",
			frames: []Output{{Data: []byte("a")}, {Data: []byte("s"), Snapshot: true}, {Data: []byte("b")}},
			want:   []string{"\x00a", "\x01s", "\x00b"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCoalescer(feed(tt.frames...))
			var got []string
			for {
				payload, ok := c.Next()
				if !ok {
					break
				}
				got = append(got, string(payload))
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
