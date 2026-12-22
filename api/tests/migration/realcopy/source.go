package realcopy

import "os"

const Env = "CROWBAR_REAL_STORE_COPY"

func Source() (
	dir string,
	provided bool,
) {
	dir = os.Getenv(Env)
	return dir, dir != ""
}
