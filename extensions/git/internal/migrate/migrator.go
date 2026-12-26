package migrate

type Migrator interface {
	Run() error
}
