package thread

type Mover interface {
	Move(id string, folder string, prepare *string, prepareValues *string) error
}
