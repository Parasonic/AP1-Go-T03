package datasource

import (
	"time"
	"fmt"
	"test/domain"
)


func NewStorage() *storage {
	s := &storage{}
	return s
}

func (s *storage) Create() string {
	g := &storageGame{
		uuid: generateSimpleID(),
		field: [3][3]int{},
	}
	s.bd.Store(g.uuid, g)
	return g.uuid
}

func (s *storage) Read(uuid string) (*domain.Game, bool){
	g, ok := s.bd.Load(uuid)

	if ok {
		return g.(*storageGame).gameDomainMapper(), false
	} else {
		return nil, true
	}
}

func (s *storage) Update(uuid string, dg *domain.Game) bool{
	game, ok := s.bd.Load(uuid)
	
	if !ok {
		return false
	}

	f := dg.GetField()
	
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			// game.field[i][j] = f[i][j]
			game.(*storageGame).field[i][j] = f[i][j]
		}
	}
	return true
}

func (s *storage) Delete(uuid string) {
	s.bd.Delete(uuid)
}

// func (s *storage) GetStorageGame(uuid string) *storageGame {
// 	res, ok := s.bd.Load(uuid)
// 	if ok {
// 		return res
// 	}
// }

func generateSimpleID() string {
	return fmt.Sprintf("game_%d_%d",
		time.Now().UnixNano(),
		time.Now().Unix())
}

func (sg *storageGame) gameDomainMapper() *domain.Game {
	res := domain.RemakeGame(sg.field)
	return res
}

