package script

type Action interface {
	Validate() error
}
