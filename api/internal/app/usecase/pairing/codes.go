package pairing

import (
	"context"
	"time"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

const CodeTTL = 5 * time.Minute

type Codes interface {
	Mint(
		now time.Time,
	) (
		code string,
		err error,
	)
	Describe(
		ctx context.Context,
		code string,
		digest string,
		addresses []string,
	) (
		name string,
		link string,
		picture []string,
		err error,
	)
	Redeem(
		ctx context.Context,
		code string,
		name string,
		now time.Time,
	) (
		token string,
		c domainclient.Client,
		computer string,
		err error,
	)
}
