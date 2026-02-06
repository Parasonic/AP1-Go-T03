package main

import (
	// "fmt"
	// "test/domain"
	"test/datasource"
	"test/service"
	"test/web"
)

func main () {

	repo := datasource.NewStorage()
	service := service.NewService(repo)
	web := web.NewWeb(service)

	web.RunWeb()


	// test := domain.NewGame()

	// test.PrintBoard()

	// test.MakeMove(1, 0, domain.Player1)
	// test.MakeMove(2, 1, domain.Player1)
	// test.MakeMove(1, 2, domain.Player2)
	// test.MakeMove(2, 2, domain.Player2)

	// test.PrintUuid()
	// test.PrintBoard()

	// fmt.Printf("%d\n", test.NextMove(domain.Player1))

	// test.PrintBoard()

	// // fmt.Print(test.GetBoard().CheckWin(domain.Player2))
	// fmt.Print(domain.CheckWin(test.GetField(), domain.Player2))


}