package race

type write struct {
	IfRevision uint64 `json:"if-revision"`
	Value      string `json:"value"`
}
