package courier

type Sender interface {
	Send(errands ...Errand)
}
