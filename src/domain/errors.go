package domain

import "errors"

var (
    ErrGameNotFound       = errors.New("game not found")
    ErrInvalidMove        = errors.New("invalid move")
    ErrCellOccupied       = errors.New("cell already occupied")
    ErrGameFinished       = errors.New("game is already finished")
    ErrNotYourTurn        = errors.New("not your turn")
    ErrInvalidBoardSize   = errors.New("invalid board size")
	ErrInvalidData        = errors.New("Invalid input format")
	ErrMoveOnFullBoard    = errors.New("Board full already, game over")
	ErrInvalidCoordinates = errors.New("Invalid coordinates")
)