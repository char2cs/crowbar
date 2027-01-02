package request

type MoveThread struct {
	Space     string
	ID        string
	Parent    string
	Index     int
	RequestID string
	Following []string
}
