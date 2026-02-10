package web

import "test/domain"

// "test/domain"

type service interface {
	StartGame() (*domain.Game, error)
	MakeMove(uuid string, x int, y int) (*domain.Game, error)
	GetGame(uuid string) (*domain.Game, error)
}

type Web struct {
	service service
}