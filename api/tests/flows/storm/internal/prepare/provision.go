package prepare

type Provision struct {
	Provider string
	Prepare  Prepare
	Settle   Prepare
}
