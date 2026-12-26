//go:build testhooks

package exit

type Request struct {
	Commit int64  `json:"commit"`
	Fact   string `json:"fact"`
}
