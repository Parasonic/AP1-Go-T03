package domain

import (
	"fmt"
	"time"
)

const Player1 = 1
const Player2 = 2

func NewGame () *game {
	return &game {
		uuid: generateSimpleID(),
		board: &board{
			field: [3][3]int{},
		},
	}

}

func generateSimpleID() string {
    return fmt.Sprintf("game_%d_%d", 
        time.Now().UnixNano(), 
        time.Now().Unix())
}

func (g game) check () bool {
	return true
}

func (g game) nextMove () {

}

func (g *game) CheckWin(p int)  bool{

	for i := 0; i < 3; i++ {
		if g.board.field[i][0] == p && g.board.field[i][1] == p && g.board.field[i][2] == p {
			return true
		}

		if g.board.field[0][i] == p && g.board.field[1][i] == p && g.board.field[2][i] == p {
			return true
		}
	}

	if g.board.field[0][0] == p && g.board.field[1][1] == p && g.board.field[2][2] == p {
		return true
	}

	if g.board.field[0][2] == p && g.board.field[1][1] == p && g.board.field[2][0] == p {
		return true
	}

	return false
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

	if x < 0 || x > 3 || y < 0 || y > 3 {
		return false
	} 

	x = x -1
	y = y -1

	if g.board.field[x][y] != 0 {
		return false
	}

	g.board.field[x][y] = p

	return true

}