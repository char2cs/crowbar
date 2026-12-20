package lease

type lockSlot struct {
	token chan struct{}
	refs  int
}
