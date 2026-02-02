package domain

import (
	"fmt"
	// "os"
	"time"
)

const Player1 = 1
const Player2 = 2

func NewGame() *game {
	return &game{
		uuid: generateSimpleID(),
		board: &board{
			field: [3][3]int{},
		},
	}
}

func RemakeGame(field [][]int) *game {

	g := game {
		uuid: generateSimpleID(),
		board: &board{
			field: [3][3]int{},
		},
	}

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			g.board.field[i][j] = field[i][j]
		}
	}

	return &g
}

func generateSimpleID() string {
	return fmt.Sprintf("game_%d_%d",
		time.Now().UnixNano(),
		time.Now().Unix())
}

func (g *game) check() bool {
	return true
}

func (g *game) NextMove (p int) [2]int {

	score := -1000
	var move = [2]int {-1, -1}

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

func (g *game) miniMax (p int, aiPlayer int) int {

	if p == aiPlayer {
		
		if g.board.CheckWin(p) {
			return -10
		}
		if g.board.CheckWin(changePlayer(p)) {
			return 10
		}

	} else {

		if g.board.CheckWin(changePlayer(p)) {
			return 10
		}
		if g.board.CheckWin(p) {
			return -10
		}

	}

	if g.isBoardFull() {
		return 0
	}

	score := -1000
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.board.field[i][j] == 0 {

				g.MakeMove(i, j, p)
				res := g.miniMax(changePlayer(p), aiPlayer)

				if res > score {
					score = res
				}

				g.UndoMove(i, j)

			}

		}
	}

	if p != aiPlayer {
		score *= -1
	} 
	return score
}

func changePlayer(p int) int {
	if p == Player1 {
		return Player2
	} else {
		return Player1
	}
}


func (board *board) CheckWin(p int) bool{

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

func (g *game) GetBoard() *board {
	return g.board
}

func (g *game) GetField() [3][3]int {
	return g.board.field
}

func (g *game) isBoardFull() bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.board.field[i][j] == 0 {
				return false
			}
		}
	}
	return true
}

func (g *game) PrintUuid() {
	fmt.Printf("%s\n", g.uuid)
}

func (g *game) PrintBoard() {
	for i := 0; i < 3; i++ {
		fmt.Printf("%d %d %d\n",
			g.board.field[i][0],
			g.board.field[i][1],
			g.board.field[i][2])
	}
}

func (g *game) MakeMove(x int, y int, p int) bool {

	if x < 0 || x > 2 || y < 0 || y > 2 {
		return false
	}

	// x = x - 1
	// y = y - 1

	if g.board.field[x][y] != 0 {
		return false
	}

	g.board.field[x][y] = p

	return true

}

func (g *game) UndoMove(x int, y int) {
	g.board.field[x][y] = 0
}