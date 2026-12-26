package lease

import "context"

type holding struct {
	leasing   *leasing
	threadID  string
	unlock    func()
	closePark func()
}

func (k *holding) Release() {
	k.unlock()
	k.closePark()
}

func (k *holding) Outside(
	park context.Context,
	wait func() error,
) error {
	k.unlock()
	k.unlock = func() {}
	err := wait()
	if err == nil {
		k.unlock, err = k.leasing.locks.Lock(park, k.threadID)
	}
	if err != nil {
		k.unlock = func() {}
		return k.leasing.parks.Err(park, err)
	}
	return nil
}
