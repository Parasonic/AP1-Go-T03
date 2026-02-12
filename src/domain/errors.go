package domainerrors

import "errors"

var (
    ErrGameNotFound       = errors.New("Game not found")
    ErrInvalidMove        = errors.New("Invalid move")
    ErrCellOccupied       = errors.New("Cell already occupied")
    ErrGameFinished       = errors.New("Game is already finished")
    ErrNotYourTurn        = errors.New("Not your turn")
    ErrInvalidBoardSize   = errors.New("Invalid board size")
	ErrInvalidData        = errors.New("Invalid input format")
	ErrMoveOnFullBoard    = errors.New("Board full already, game over")
	ErrInvalidCoordinates = errors.New("Invalid coordinates")
)