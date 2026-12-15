package folder

type Spec struct {
	SpaceID   string
	Key       string
	Parent    *string
	Path      *string
	Style     Style
	State     State
	ForThread *string
}
