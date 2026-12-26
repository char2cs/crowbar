package mount

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	mountCommand   = "mount"
	unmountCommand = "umount"
	imageCommand   = "hdiutil"
	tmpfsType      = "tmpfs"
	sizeOptionKey  = "size="
	inodeOptionKey = ",nr_inodes="
	bytesPerInode  = 4 << 10
	decimalBase    = 10
)

var ErrMountDenied = errors.New("fault: mounting is not permitted here")

type Tmpfs struct {
	dir     string
	size    int64
	mount   CommandFunc
	unmount CommandFunc
}

func NewTmpfs(
	dir string,
	sizeBytes int64,
	mount CommandFunc,
	unmount CommandFunc,
) Tmpfs {
	return Tmpfs{dir: dir, size: sizeBytes, mount: mount, unmount: unmount}
}

func (t Tmpfs) Dir() string {
	return t.dir
}

func (t Tmpfs) Mount(
	ctx context.Context,
) error {
	option := sizeOptionKey + strconv.FormatInt(t.size, decimalBase) +
		inodeOptionKey + strconv.FormatInt(t.size/bytesPerInode, decimalBase)
	output, err := t.mount(ctx, "-t", tmpfsType, "-o", option, tmpfsType, t.dir)
	if err != nil {
		return fmt.Errorf("mount tmpfs %s: %w: %s", t.dir, classifyMount(err, output), output)
	}
	return nil
}

func (t Tmpfs) Unmount(
	ctx context.Context,
) error {
	if output, err := t.unmount(ctx, t.dir); err != nil {
		return fmt.Errorf("unmount tmpfs %s: %w: %s", t.dir, err, output)
	}
	return nil
}

func denialMarkers() []string {
	return []string{"permission denied", "must be superuser", "not permitted"}
}

func classifyMount(
	err error,
	output []byte,
) error {
	text := strings.ToLower(string(output))
	for _, marker := range denialMarkers() {
		if strings.Contains(text, marker) {
			return errors.Join(ErrMountDenied, err)
		}
	}
	return err
}
