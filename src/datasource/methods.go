package datasource

import (
	"time"
	"fmt"
)


func NewStorage() *storage {
	s := storage{}
	return &s
}

func NewGame() *storageGame {
	g := storageGame{
		uuid: generateSimpleID(),
		field: [3][3]int{},
	}
	return &g
}

func (s *storage) SaveGame (g *storageGame) {
	s.bd.Store(g.uuid, g)
}

func (s *storage) GetGame (uuid string) *storageGame{
	g, ok := s.bd.Load(uuid)

	if ok {
		return g.(*storageGame)
	} else {
		return nil
	}
}

func generateSimpleID() string {
	return fmt.Sprintf("game_%d_%d",
		time.Now().UnixNano(),
		time.Now().Unix())
}