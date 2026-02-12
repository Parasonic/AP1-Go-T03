package service

import (
	"domain/model"
)

type repo interface {
	Create() string
	Read(uuid string) (*model.Game, error)
	Update(uuid string, dg *model.Game) bool
	Delete(uuid string)
}