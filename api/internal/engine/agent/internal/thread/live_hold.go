package thread

import "context"

type LiveHold struct {
	holds     *LiveHolds
	threadID  string
	unlock    func()
	closePark func()
}

func (k *LiveHold) Release() {
	k.unlock()
	k.closePark()
}

func (k *LiveHold) Outside(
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
