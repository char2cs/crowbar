package forge

type Exec interface {
	Run(call Call) (out Output, err error)
}
