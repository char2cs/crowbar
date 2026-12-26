package apply

type Routines map[int]Routine

func (i Routines) Has(
	number int,
) bool {
	return i[number].Apply != nil
}
