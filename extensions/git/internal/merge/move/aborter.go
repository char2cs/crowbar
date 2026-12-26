package move

type Aborter interface {
	Abort(dir string) error
}
