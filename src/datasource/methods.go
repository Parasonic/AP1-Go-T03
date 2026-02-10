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

func (s *storage) Read(uuid string) (*domain.Game, error){
	g, ok := s.bd.Load(uuid)

	if ok {
		return g.(*storageGame).gameDomainMapper(), nil
	} else {
		return nil, domain.ErrGameNotFound
	}
}

func (s *storage) Update(uuid string, dg *domain.Game) bool{
	sGame, ok := s.bd.Load(uuid)
	
	if !ok {
		return false
	}

	// 2. Преобразуем domain.Game в DTO
    gameDTO := dg.ToData()
    
    // 3. Проверяем соответствие UUID (опционально, но рекомендуется)
    if gameDTO.UUID != uuid {
        return false
    }
    
    // 4. Получаем storageGame и обновляем его из DTO
    sg := sGame.(*storageGame)
    
    // 5. Обновляем все поля storageGame
    sg.uuid = gameDTO.UUID
    sg.field = gameDTO.Board
    sg.isFinished = gameDTO.IsFinished
    sg.winner = gameDTO.Winner
    sg.isDraw = gameDTO.IsDraw
    
    // 6. Сохраняем обратно
    s.bd.Store(uuid, sg)
    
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
	res := domain.RemakeGame(sg.uuid, sg.field, sg.isFinished, sg.isDraw, sg.winner)
	return res
}

func (storage *storageGame) domainGameMapper(dg *domain.Game, sg *storageGame) {
	sg.field = dg.GetField()
	sg.uuid = dg.GetUuid() 
}