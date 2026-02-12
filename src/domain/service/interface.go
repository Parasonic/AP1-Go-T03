package service

import (
	"local.com/domain/model"
)

type Repo interface {
	Create() string
	Read(uuid string) (*model.Game, error)
	Update(uuid string, dg *model.Game) bool
	Delete(uuid string)
}
