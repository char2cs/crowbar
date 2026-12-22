package race

type raceWrite struct {
	IfRevision uint64 `json:"if-revision"`
	Value      string `json:"value"`
}
