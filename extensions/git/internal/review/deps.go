package review

type Deps struct {
	Reader  Reader
	Writer  Writer
	Events  Events
	Calls   Calls
	Avatars Avatars
	Clock   Clock
	Minter  Minter
}
