package domain


type GameDTO struct {
    UUID        string
    Board       [3][3]int 
    IsFinished  bool 
    Winner      int
    IsDraw      bool
}

func (g *Game) ToData() GameDTO {
    return GameDTO{
        UUID:       g.uuid,
        Board:      g.board.field,
        IsFinished: g.isFinished,
        Winner:     g.winner,
        IsDraw:     g.isDraw,
    }
}