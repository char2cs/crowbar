package exclusion

type lockSlot struct {
	token chan struct{}
	refs  int
}
