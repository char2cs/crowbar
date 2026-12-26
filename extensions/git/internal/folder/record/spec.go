package record

type Spec struct {
	Key       string
	Parent    *string
	Path      *string
	Style     Style
	State     State
	ForThread *string
}

func PathText(path *string) string {
	if path == nil {
		return ""
	}
	return *path
}
