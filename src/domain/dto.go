package domain

type GameDTO struct {
	UUID       string
	Board      [3][3]int
	IsFinished bool
	Winner     int
	IsDraw     bool
}
