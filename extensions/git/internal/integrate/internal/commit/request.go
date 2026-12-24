package commit

type Request struct {
	Space   string
	Key     string
	Chosen  []string
	Subject string
	Body    string
}
