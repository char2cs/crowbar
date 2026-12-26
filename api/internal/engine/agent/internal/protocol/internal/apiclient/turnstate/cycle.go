package turnstate

type Cycle interface {
	Begin(canonical string)
	Hold()
	Clear()
}
