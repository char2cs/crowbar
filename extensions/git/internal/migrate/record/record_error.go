package record

type Error struct {
	Key    string
	Reason string
}

func (e Error) Error() string {
	return "migrate: hand-off record " + e.Key + ": " + e.Reason
}
