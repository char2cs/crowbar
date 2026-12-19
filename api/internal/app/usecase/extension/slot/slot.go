package slot

func New(
	puller SlotPuller,
) Slots {
	return &slotter{puller: puller}
}
