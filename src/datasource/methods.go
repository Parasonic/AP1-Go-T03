package datasource

import (
	"fmt"
	"local.com/domain/model"
	"time"
	"local.com/domain"
)

func NewStorage() *storage {
	s := &storage{}
	return s
}

func (s *storage) Create() string {
	g := &storageGame{
		uuid:  generateSimpleID(),
		field: [3][3]int{},
	}
	s.bd.Store(g.uuid, g)
	return g.uuid
}

func (s *storage) Read(uuid string) (*model.Game, error) {
	g, ok := s.bd.Load(uuid)

	if ok {
		return g.(*storageGame).gameDomainMapper(), nil
	} else {
		return nil, domainerrors.ErrGameNotFound
	}
}

func (s *storage) Update(uuid string, dg *model.Game) bool {
	sGame, ok := s.bd.Load(uuid)
	if !ok {
		return false
	}

	gameDTO := dg.DomainDTO()
	if gameDTO.UUID != uuid {
		return false
	}

	sg := sGame.(*storageGame)
	domainDTOtoStorage(sg, &gameDTO)

	s.bd.Store(uuid, sg)
	return true
}

func (s *storage) Delete(uuid string) {
	s.bd.Delete(uuid)
}

func generateSimpleID() string {
	return fmt.Sprintf("game_%d_%d",
		time.Now().UnixNano(),
		time.Now().Unix())
}

