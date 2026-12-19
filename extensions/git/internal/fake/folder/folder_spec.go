package folder

type FolderSpec struct {
	SpaceID   string
	Key       string
	Parent    *string
	Path      *string
	Style     Style
	State     FolderState
	ForThread *string
}
