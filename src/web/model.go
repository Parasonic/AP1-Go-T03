package web

import "test/domain"

// "test/domain"

type service interface {
	StartGame() (*domain.Game, bool)
	MakeMove(uuid string, coordinates [2]int)
}

type Web struct {
	service service
}