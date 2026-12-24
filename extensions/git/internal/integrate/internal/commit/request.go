package commit

type Request struct {
	Space   string
	Key     string
	Chosen  []string
	Skipped []string
	Subject string
	Body    string
}
