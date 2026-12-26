package request

type MoveFolder struct {
	Space  string
	ID     string
	Parent string
	Index  int
}
