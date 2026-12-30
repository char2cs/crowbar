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
	link = pairingLink(name, code, digest, addresses)
	rows, err = picture(link)
	if err != nil {
		return "", nil, fmt.Errorf("offer: picture the link: %w", err)
	}
	return link, rows, nil
}
