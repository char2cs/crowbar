package migrate

import (
	"os"
)

type homeLock struct {
	file *os.File
}
