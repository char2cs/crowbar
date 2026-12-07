package transcript

type toolKeys struct {
	turnID, name, input string
	kind, target        string
	cwd, ref            string
	phases              []string
	seq                 int64
}
