package main

import (
	"fmt"
	"test/domain"
)

func main () {

	test := domain.NewGame()

	test.PrintBoard()

	test.MakeMove(1, 2, domain.Player2)
	test.MakeMove(2, 2, domain.Player2)
	test.MakeMove(3, 2, domain.Player2)

	test.PrintUuid()
	test.PrintBoard()

	// fmt.Print(test.GetBoard().CheckWin(domain.Player2))
	fmt.Print(domain.CheckWin(test.GetField(), domain.Player2))


}