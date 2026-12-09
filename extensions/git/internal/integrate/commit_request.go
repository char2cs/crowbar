package integrate

type CommitRequest struct {
	Space   string
	Key     string
	Chosen  []string
	Staged  []string
	Subject string
	Body    string
}
