package webmodel

import "local.com/domain/model"

type Service interface {
	StartGame() (*model.Game, error)
	MakeMove(uuid string, x int, y int) (*model.Game, error)
	GetGame(uuid string) (*model.Game, error)
}

type Web struct {
	service Service
}
