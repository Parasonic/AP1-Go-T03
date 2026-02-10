package service

import (
	"test/domain"
)

type repo interface {
	Create() string
	Read(uuid string) (*domain.Game, error)
	Update(uuid string, dg *domain.Game) bool
	Delete(uuid string)
}

type Service struct {
	repo repo

}