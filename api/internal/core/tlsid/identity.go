package tlsid

import "crypto/tls"

type Identity struct {
	Certificate tls.Certificate
	Fingerprint string
	Digest      string
}
