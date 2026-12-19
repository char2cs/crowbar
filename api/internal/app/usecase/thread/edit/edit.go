package edit

func New(
	settings Settings,
) Edits {
	return &editService{settings: settings}
}
