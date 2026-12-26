package lifecycle

type Job struct {
	Kind     string
	Label    string
	Busy     string
	Stranded string
	Keys     []string
}
