package refcount

type refcountHeld struct {
	res RefcountResource
	key string
}
