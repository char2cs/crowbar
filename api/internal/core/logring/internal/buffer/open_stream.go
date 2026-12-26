package buffer

import (
	"github.com/char2cs/crowbar/api/internal/core/logring/stream"
)

type openStream struct {
	ring       *Buffer
	subscriber *subscriber
	replay     []stream.Record
	seq        uint64
	reset      bool
}

func (s *openStream) Replay() []stream.Record {
	return s.replay
}

func (s *openStream) Seq() uint64 {
	return s.seq
}

func (s *openStream) Reset() bool {
	return s.reset
}

func (s *openStream) Live() <-chan stream.Record {
	return s.subscriber.records
}

func (s *openStream) Close() {
	s.ring.unsubscribe(s.subscriber)
}
