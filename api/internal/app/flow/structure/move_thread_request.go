package structure

type MoveThreadRequest struct {
	Space     string
	ID        string
	Parent    string
	Index     int
	RequestID string
}
