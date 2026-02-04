package datasource

import (
	"test/domain"
)

type serviceInternal interface {
	Create() string
	Read(uuid string) (*domain.Game, bool)
	Update(uuid string, dg *domain.Game) bool
	Delete(uuid string)
}

type Service struct {
	repo serviceInternal

}