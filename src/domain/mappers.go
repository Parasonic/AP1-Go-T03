package domain


func (g *Game) DomainDTO() GameDTO {
	return GameDTO{
		UUID:       g.uuid,
		Board:      g.board.field,
		IsFinished: g.isFinished,
		Winner:     g.winner,
		IsDraw:     g.isDraw,
	}
}
