package migrate

type RecordError struct {
	Key    string
	Reason string
}

func (e RecordError) Error() string {
	return "migrate: hand-off record " + e.Key + ": " + e.Reason
}
