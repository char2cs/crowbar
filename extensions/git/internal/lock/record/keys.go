package record

const keyRoot = "locks/"

func recordKey(owner string) string {
	return keyRoot + owner
}
