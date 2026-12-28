package save

type CommitRequest struct {
	Dir     string
	Chosen  []string
	Leaving []string
	Subject string
	Body    string
}
