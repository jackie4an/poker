package game

type cmd any

type startCmd struct{}

type joinCmd struct {
	uid     string
	balance int64
	resp    chan JoinResponse // buffer 1
}
