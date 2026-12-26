package auth

type failure string

const ErrClientRevoked = failure("auth: client was revoked during the upgrade")

func (f failure) Error() (message string) {
	return string(f)
}
