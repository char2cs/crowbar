package testutil

type RecordedRequest struct {
	Method      string
	Path        string
	Body        string
	HasAuth     bool
	LastEventID string
}
