package mount

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	imageSuffix     = ".dmg"
	imageFilesystem = "HFS+"
	imageName       = "limited"
	kibibyteUnit    = "k"
	bytesPerKibi    = 1 << 10
)

type Image struct {
	dir  string
	size int64
	run  CommandFunc
}

func NewImage(
	dir string,
	sizeBytes int64,
	run CommandFunc,
) Image {
	return Image{dir: dir, size: sizeBytes, run: run}
}

func (i Image) Mount(
	ctx context.Context,
) error {
	size := strconv.FormatInt(i.size/bytesPerKibi, decimalBase) + kibibyteUnit
	output, err := i.run(ctx, "create", "-quiet", "-size", size, "-fs", imageFilesystem, "-volname", imageName, i.file())
	if err != nil {
		return fmt.Errorf("create image %s: %w: %s", i.file(), classifyMount(err, output), output)
	}
	output, err = i.run(ctx, "attach", "-quiet", "-nobrowse", "-mountpoint", i.dir, i.file())
	if err != nil {
		return errors.Join(fmt.Errorf("attach image %s: %w: %s", i.dir, classifyMount(err, output), output), os.RemoveAll(i.file()))
	}
	return nil
}

func (i Image) Unmount(
	ctx context.Context,
) error {
	if output, err := i.run(ctx, "detach", "-quiet", i.dir); err != nil {
		return fmt.Errorf("detach image %s: %w: %s", i.dir, err, output)
	}
	if err := os.RemoveAll(i.file()); err != nil {
		return fmt.Errorf("remove image %s: %w", i.file(), err)
	}
	return nil
}

func (i Image) file() string {
	return i.dir + imageSuffix
}
