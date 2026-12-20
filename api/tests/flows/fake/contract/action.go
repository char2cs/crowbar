package contract

type Action interface {
	Validate() error
}
