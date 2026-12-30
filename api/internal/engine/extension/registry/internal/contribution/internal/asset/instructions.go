package asset

import "fmt"

const textMax = 8 << 10

func Instructions(
	data []byte,
) error {
	if len(data) > textMax {
		return fmt.Errorf("must be %d bytes at most", textMax)
	}
	return nil
}
