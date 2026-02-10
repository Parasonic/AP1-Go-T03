package domain

import (
	"fmt"
	// "strconv"
	// "os"
	// "time"
)

const Player1 = 1
const Player2 = 2

// func NewGame() *Game {
// 	return &Game{
// 		uuid: generateSimpleID(),
// 		board: &board{
// 			field: [3][3]int{},
// 		},
// 	}
// }

func RemakeGame(uuid string, field [3][3]int, isFinished, isDraw bool, winner int) *Game {
    return &Game{
        uuid:       uuid,
        board:      &board{field: field}, // можно сразу присвоить
        isFinished: isFinished,
        isDraw:     isDraw,
        winner:     winner,
    }
}

// func RemakeGame(uuid string, field [3][3]int) *Game {

// 	g := Game{
// 		uuid: uuid,
// 		board: &board{
// 			field: [3][3]int{},
// 		},
// 	}

// 	for i := 0; i < 3; i++ {
// 		for j := 0; j < 3; j++ {
// 			g.board.field[i][j] = field[i][j]
// 		}
// 	}

// 	return &g
// }

// func (b *board) getField() [3][3]int {
// 	return b.field
// }

// func generateSimpleID() string {
// 	return fmt.Sprintf("game_%d_%d",
// 		time.Now().UnixNano(),
// 		time.Now().Unix())
// }

func (g *Game) check() bool {
	return true
}


func (g *Game) ValidateBoard(newField [3][3]int) (bool, error, int, int) {
    currentField := g.GetField()
    
    var changes int
	var lastMoveX, lastMoveY int = -1, -1
    
    // Проходим по всем клеткам
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            current := currentField[i][j]
            new := newField[i][j]
            
            // Проверка на валидные значения
            if new != 0 && new != Player1 && new != Player2 {
                return false, fmt.Errorf("invalid value %d at position [%d][%d]", new, i, j), -1, -1
            }
            
            // Если клетка изменилась
            if current != new {
                changes++
				lastMoveX, lastMoveY = i, j
                
                // Нельзя изменить уже занятую клетку
                if current != 0 {
                    return false, fmt.Errorf("cell [%d][%d] was already occupied by player %d", 
                        i, j, current), -1, -1
                }
                
                // Нельзя "очистить" клетку (поставить 0 вместо фигуры)
                if new == 0 {
                    return false, fmt.Errorf("cannot clear cell [%d][%d]", i, j), -1, -1
                }
            }
        }
    }
    
    // Если изменений нет - поле валидно
    if changes == 0 {
        return true, nil, -1, -1
    }
    
    // Если больше одного изменения
    if changes > 1 {
        return false, fmt.Errorf("more than one move detected: %d changes", changes), -1, -1
    }
    
    return true, nil, lastMoveX, lastMoveY
}


func (g *Game) NextMove(p int) [2]int {

	score := -1000
	var move = [2]int{-1, -1}

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.board.field[i][j] == 0 {
				g.MakeMove(i, j, p)

				res := g.miniMax(changePlayer(p), p)

				if res > score {
					score = res
					move[0] = i
					move[1] = j
				}

				g.UndoMove(i, j)
			}
		}
	}

	return move
}

func (g *Game) miniMax(p int, aiPlayer int) int {

	// Базовые случаи
	if g.board.CheckWin(aiPlayer) {
		return 10
	}
	if g.board.CheckWin(changePlayer(aiPlayer)) {
		return -10
	}
	if g.IsBoardFull() {
		return 0
	}

	if p == aiPlayer {
		// Ход AI → максимум
		best := -1000

		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if g.board.field[i][j] == 0 {
					g.MakeMove(i, j, p)

					res := g.miniMax(changePlayer(p), aiPlayer)
					if res > best {
						best = res
					}

					g.UndoMove(i, j)
				}
			}
		}
		return best
	} else {
		// Ход противника → минимум
		best := 1000

		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if g.board.field[i][j] == 0 {
					g.MakeMove(i, j, p)

					res := g.miniMax(changePlayer(p), aiPlayer)
					if res < best {
						best = res
					}

					g.UndoMove(i, j)
				}
			}
		}
		return best
	}
}


// func (g *Game) miniMax(p int, aiPlayer int) int {

// 	if p == aiPlayer {

// 		if g.board.CheckWin(p) {
// 			return -10
// 		}
// 		if g.board.CheckWin(changePlayer(p)) {
// 			return 10
// 		}

// 	} else {

// 		if g.board.CheckWin(changePlayer(p)) {
// 			return 10
// 		}
// 		if g.board.CheckWin(p) {
// 			return -10
// 		}

// 	}

// 	if g.IsBoardFull() {
// 		return 0
// 	}

// 	score := -1000
// 	for i := 0; i < 3; i++ {
// 		for j := 0; j < 3; j++ {
// 			if g.board.field[i][j] == 0 {

// 				g.MakeMove(i, j, p)
// 				res := g.miniMax(changePlayer(p), aiPlayer)

// 				if res > score {
// 					score = res
// 				}

// 				g.UndoMove(i, j)

// 			}

// 		}
// 	}

// 	if p != aiPlayer {
// 		score *= -1
// 	}
// 	return score
// }

func changePlayer(p int) int {
	if p == Player1 {
		return Player2
	} else {
		return Player1
	}
}

func (board *board) CheckWin(p int) bool {

	for i := 0; i < 3; i++ {
		if board.field[i][0] == p && board.field[i][1] == p && board.field[i][2] == p {
			return true
		}

		if board.field[0][i] == p && board.field[1][i] == p && board.field[2][i] == p {
			return true
		}
	}

	if board.field[0][0] == p && board.field[1][1] == p && board.field[2][2] == p {
		return true
	}

	if board.field[0][2] == p && board.field[1][1] == p && board.field[2][0] == p {
		return true
	}

	return false
}

func CheckWin(board [3][3]int, p int) bool {

	for i := 0; i < 3; i++ {
		if board[i][0] == p && board[i][1] == p && board[i][2] == p {
			return true
		}

		if board[0][i] == p && board[1][i] == p && board[2][i] == p {
			return true
		}
	}

	if board[0][0] == p && board[1][1] == p && board[2][2] == p {
		return true
	}

	if board[0][2] == p && board[1][1] == p && board[2][0] == p {
		return true
	}

	return false
}

func (g *Game) GetBoard() *board {
	return g.board
}

func (g *Game) GetField() [3][3]int {
	return g.board.field
}

func (g *Game) IsBoardFull() bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.board.field[i][j] == 0 {
				return false
			}
		}
	}
	return true
}

func (g *Game) IsGameFinished() (bool, error) {
	if g.isFinished {
		return true, ErrGameFinished
	}
	return false, nil
}

func (g *Game) PrintUuid() {
	fmt.Printf("%s\n", g.uuid)
}

func (g *Game) GetUuid() string{
	return g.uuid
}

func (g *Game) PrintBoard() {
	for i := 0; i < 3; i++ {
		fmt.Printf("%d %d %d\n",
			g.board.field[i][0],
			g.board.field[i][1],
			g.board.field[i][2])
	}
}

// func (g *Game) BoardText() string {
// 	var res string
// 	res += "UUID: " + g.uuid + "\n"
// 	for i := 0; i < 3; i++ {
// 		res += fmt.Sprintf("%d %d %d\n",
// 				g.board.field[i][0],
// 				g.board.field[i][1],
// 				g.board.field[i][2])
// 	}
// 	res += "Is draw: " + strconv.FormatBool(g.isDraw) + "\n"
// 	res += "Is finished: " + strconv.FormatBool(g.isFinished) + "\n"
// 	res += "Winner: " + strconv.FormatInt(int64(g.winner), 10) + "\n"
// 	return res
// }

func (g *Game) CheckMove(x int, y int, p int) (bool, error) {

	if x < 0 || x > 2 || y < 0 || y > 2 {
		return false, ErrInvalidCoordinates
	}

	if g.board.field[x][y] != 0 {
		return false, ErrInvalidCoordinates
	}

	return true, nil
}

func (g *Game) MakeMove(x int, y int, p int) (bool, error) {

	_, err := g.CheckMove(x, y, p)
	if err != nil {
		return false, err
	}

	if g.isFinished {
		return false, ErrGameFinished
	}

	g.board.field[x][y] = p

	return true, nil
}

func (g *Game) UndoMove(x int, y int) {
	g.board.field[x][y] = 0
}

func (g *Game) EvaluateGame() bool {
    if g.board.CheckWin(Player1) {
        g.isFinished = true
		g.winner = Player1
		return true
    }
    
    if g.board.CheckWin(Player2) {
		g.isFinished = true
		g.winner = Player2
		return true
    }
    
	if g.IsBoardFull() {
		g.isDraw = true
		return true
	}

    return false
}