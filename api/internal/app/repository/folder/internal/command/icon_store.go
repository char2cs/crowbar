package command

import "fmt"

func (w *Writer) StoreIcon(
	image []byte,
) (
	ref string,
	err error,
) {
	if len(image) == 0 {
		return "", ErrEmptyImage
	}
	release := w.blobs.Naming()
	defer release()
	if _, err = w.blobs.Put(image); err != nil {
		return "", fmt.Errorf("folder: store icon: %w", err)
	}
	return IconRef(image), nil
}
