package logring

type openStream struct {
	ring       *ringBuffer
	subscriber *subscriber
	snapshot   Snapshot
}

func (s *openStream) Snapshot() Snapshot {
	return s.snapshot
}

func (s *openStream) Live() <-chan Record {
	return s.subscriber.records
}

func (s *openStream) Close() {
	s.ring.unsubscribe(s.subscriber)
}
