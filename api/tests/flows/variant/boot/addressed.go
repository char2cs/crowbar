package boot

import (
	"errors"
	"fmt"

	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

var ErrNoAddress = errors.New("variant: the running engine does not report an address")

type addressed interface {
	Address() string
}

func AddressOf(
	host *domainboot.Host,
) (
	address string,
	err error,
) {
	current, err := host.Current()
	if err != nil {
		return "", fmt.Errorf("address of engine: %w", err)
	}
	located, ok := current.(addressed)
	if !ok {
		return "", fmt.Errorf("address of engine: %T: %w", current, ErrNoAddress)
	}
	return located.Address(), nil
}
