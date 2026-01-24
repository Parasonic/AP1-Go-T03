package domain

type board struct {
	field [3][3]int
}

type game struct {
	uuid string
	board *board
}


