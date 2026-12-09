package branchout

type cutting struct {
	space  string
	thread string
	turn   string
	cwd    string
	branch string
	key    string
	path   string
	root   string
	parent string
}

func (c cutting) spec() Spec {
	return Spec{
		Key:       c.key,
		Parent:    &c.parent,
		Path:      &c.path,
		Style:     Style{Font: FontText, Label: c.branch, TitleFrom: TitleFromThread},
		State:     State{Phase: PhaseReady},
		ForThread: &c.thread,
	}
}
