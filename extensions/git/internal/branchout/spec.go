package branchout

type Spec struct {
	Key       string
	Parent    *string
	Path      *string
	Style     Style
	State     State
	ForThread *string
}
