package domain

type board struct {
	field [3][3]int
}

type Game struct {
	uuid  string
	board *board
	isFinished bool
	isDraw bool
	winner int
}
