package commit

type Request struct {
	Space   string
	Key     string
	Chosen  []string
	Staged  []string
	Subject string
	Body    string
}
