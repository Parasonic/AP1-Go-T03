package repository

import (
	"fmt"
	"time"
	"sync"

	"local.com/domain"
	"local.com/domain/model"
	"local.com/datasource/datamodel"
	"local.com/datasource/datamapper"
)

type storage struct {
	bd sync.Map
}

func NewStorage() *storage {
	s := &storage{}
	return s
}

func (s *storage) Create() string {
	g := &datamodel.StorageGame{
		Uuid:  generateSimpleID(),
		Field: [3][3]int{},
	}
	s.bd.Store(g.Uuid, g)
	return g.Uuid
}

func (s *storage) Read(uuid string) (*model.Game, error) {
	g, ok := s.bd.Load(uuid)

	if ok {
		return gameDomainMapper(g.(*datamodel.StorageGame)), nil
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

	sg := sGame.(*datamodel.StorageGame)
	datamapper.DomainDTOtoStorage(sg, &gameDTO)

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

func gameDomainMapper(sg *datamodel.StorageGame) *model.Game {
	res := model.RemakeGame(sg.Uuid, sg.Field, sg.IsFinished, sg.IsDraw, sg.Winner)
	return res
}
