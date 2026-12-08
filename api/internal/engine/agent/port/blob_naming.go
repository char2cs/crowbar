package port

type BlobNaming interface {
	Naming() func()
}
