package offer

import "fmt"

func Compose(
	name string,
	code string,
	digest string,
	addresses []string,
) (
	link string,
	rows []string,
	err error,
) {
	named := phoneAddresses(addresses)
	if len(named) == 0 {
		return "", nil, nil
	}
	link = pairingLink(name, code, digest, named)
	rows, err = picture(link)
	if err != nil {
		return "", nil, fmt.Errorf("offer: picture the link: %w", err)
	}
	return link, rows, nil
}
