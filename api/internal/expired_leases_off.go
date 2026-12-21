//go:build !testhooks

package internal

func bindExpiredLeases(
	_ func(count ExpiredLeases),
	_ expiredCounter,
	_ Clock,
) {
}
