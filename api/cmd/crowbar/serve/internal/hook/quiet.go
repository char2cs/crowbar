//go:build !testhooks

package hook

func New() Hook {
	return Hook{}
}
