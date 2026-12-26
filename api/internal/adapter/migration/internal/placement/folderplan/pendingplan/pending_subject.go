package pendingplan

type pendingSubject struct {
	space  string
	folder string
	name   string
}

func (s pendingSubject) target() (
	target string,
) {
	if s.folder != "" {
		return s.folder
	}
	return s.space
}
