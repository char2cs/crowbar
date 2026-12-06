package blob

import (
	"fmt"
	"os"
	"slices"
)

const MaxPayloadBytes = 8 << 20

const truncationMarker = "\n\n[crowbar: payload truncated at 8 MiB]"

func (s *Store) Put(
	data []byte,
) (
	string,
	error,
) {
	if len(data) == 0 {
		return "", nil
	}
	payload := truncate(data)
	ref := refOf(payload)
	path, dir := s.pathFor(ref)
	if _, statErr := os.Stat(path); statErr == nil {
		return ref, nil
	}
	if err := os.MkdirAll(dir, privateDirMode); err != nil {
		return "", fmt.Errorf("blob: mkdir: %w", err)
	}
	if err := writeDurable(path, payload); err != nil {
		return "", err
	}
	return ref, nil
}

func truncate(
	data []byte,
) []byte {
	if len(data) <= MaxPayloadBytes {
		return data
	}
	return slices.Concat(data[:MaxPayloadBytes], []byte(truncationMarker))
}
