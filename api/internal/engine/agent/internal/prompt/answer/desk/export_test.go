package desk

func (d *Desk) Holds(
	askID string,
) bool {
	return !d.unheld(askID)
}
