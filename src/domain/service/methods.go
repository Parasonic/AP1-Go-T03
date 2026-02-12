package service

import (
	domainerrors "local.com/domain"
	"local.com/domain/model"
)

// "test/domain"

func NewService(bd Repo) *Service {
	service := Service{
		Repo: bd,
	}
	return &service
}

func (service *Service) StartGame() (*model.Game, error) {
	uuid := service.Repo.Create()
	domain, err := service.Repo.Read(uuid)

	if err != nil {
		// domain.PrintBoard()
		return nil, err
	} else {
		return domain, nil
	}
}

func (service *Service) GetGame(uuid string) (*model.Game, error) {
	domain, err := service.Repo.Read(uuid)

	if err != nil {
		return nil, err
		// domain.PrintBoard()
	} else {
		return domain, nil
	}
}

func (*Service) CheckData(uuid string, new [3][3]int) bool {
	return true
}

func (service *Service) MakeMove(uuid string, x int, y int) (*model.Game, error) {
	domainGame, err := service.Repo.Read(uuid)

	if err != nil {
		return nil, err
	}

	_, err2 := domainGame.IsGameFinished()

	if err2 != nil {
		return nil, domainerrors.ErrGameFinished
	}

	_, err3 := domainGame.MakeMove(x, y, 2)
	if err3 != nil {
		return nil, err3
	}

	domainGame.EvaluateGame()

	_, err4 := domainGame.IsGameFinished()

	if err4 == nil {
		next := domainGame.NextMove(1)
		domainGame.MakeMove(next[0], next[1], 1)
		domainGame.EvaluateGame()
	}

	service.Repo.Update(uuid, domainGame)

	return domainGame, nil
}
