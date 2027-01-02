package structure

type MoveRequest struct {
	Space     string
	ID        string
	Parent    string
	Index     int
	RequestID string
	Following []string
}
