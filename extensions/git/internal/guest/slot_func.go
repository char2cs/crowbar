package guest

type SlotFunc func(call Call) ([]SlotItem, error)
