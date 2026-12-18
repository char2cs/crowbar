package slowfs

import (
	"fmt"

	"github.com/hanwen/go-fuse/v2/fuse"
)

type SlowMount struct {
	server *fuse.Server
}

func (m SlowMount) Unmount() error {
	if err := m.server.Unmount(); err != nil {
		return fmt.Errorf("unmount slow fs: %w", err)
	}
	m.server.Wait()
	return nil
}
