package lock

const keyRoot = "locks/"

func recordKey(owner string) string {
	return keyRoot + owner
}
