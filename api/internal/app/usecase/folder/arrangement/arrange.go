package arrangement

func New(
	moves Moves,
	deletes Deletes,
) Arranger {
	return &arrangeService{moves: moves, deletes: deletes}
}
