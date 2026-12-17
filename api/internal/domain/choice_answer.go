package domain

type ChoiceAnswer struct {
	Question ActivityChoiceQuestion
	Picked   []ActivityChoiceOption
}
