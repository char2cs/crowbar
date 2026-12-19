package repo

type Restorer interface {
	LeaveAsFound(dir string) error
}
