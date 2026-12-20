package lease

import "context"

type Hold struct {
	holds     *Holds
	threadID  string
	unlock    func()
	closePark func()
}

func (k *Hold) Release() {
	k.unlock()
	k.closePark()
}

func (k *Hold) Outside(
	park context.Context,
	wait func() error,
) error {
	k.unlock()
	k.unlock = func() {}
	err := wait()
	if err == nil {
		k.unlock, err = k.holds.locks.Lock(park, k.threadID)
	}
	if err != nil {
		k.unlock = func() {}
		return k.holds.parks.Err(park, err)
	}
	return nil
}
