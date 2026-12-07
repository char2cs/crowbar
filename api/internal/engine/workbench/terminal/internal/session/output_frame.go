package session

type OutputFrame struct {
	SessionID string
	Data      []byte
	Snapshot  bool
}
