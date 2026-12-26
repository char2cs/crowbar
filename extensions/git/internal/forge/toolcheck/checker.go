package toolcheck

type Checker interface {
	Publish(cwd string)
}
