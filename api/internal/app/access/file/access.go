package file

type Access interface {
	Viewer
	Maker
	Changer
}
