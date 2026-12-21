package thread

type Mover interface {
	Move(id, folder string, prepare, prepareValues *string) error
}
