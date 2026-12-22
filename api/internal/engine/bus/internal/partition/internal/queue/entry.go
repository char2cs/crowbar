package queue

type entry[E any] struct {
	event       E
	replaceable bool
}
