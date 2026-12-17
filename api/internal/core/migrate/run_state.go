package migrate

type runState struct {
	id     string
	total  int
	done   int
	counts Counts
}
