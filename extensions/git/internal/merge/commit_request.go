package merge

type CommitRequest struct {
	Dir     string
	Chosen  []string
	Staged  []string
	Subject string
	Body    string
}
