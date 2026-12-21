package seam

type Layout interface {
	Parent() string
	Child() string
	TempDir() string
}
