package integrate

type Restorer interface {
	LeaveAsFound(dir string) error
}
