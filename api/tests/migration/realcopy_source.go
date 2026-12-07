package migration

import "os"

const RealCopyEnv = "CROWBAR_REAL_STORE_COPY"

func RealCopySource() (
	dir string,
	provided bool,
) {
	dir = os.Getenv(RealCopyEnv)
	return dir, dir != ""
}
