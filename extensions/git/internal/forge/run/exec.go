package run

type Exec interface {
	Run(call Call) (out Output, err error)
}
