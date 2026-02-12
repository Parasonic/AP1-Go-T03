package webmodel

import "domain/model"


type service interface {
	StartGame() (*model.Game, error)
	MakeMove(uuid string, x int, y int) (*model.Game, error)
	GetGame(uuid string) (*model.Game, error)
}

type Web struct {
	service service
}