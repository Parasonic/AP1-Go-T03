package service

import "test/domain"

// "test/domain"

func NewService(bd repo) *Service{
	service := Service{
		repo: bd,
	}
	return &service
}

func (service *Service) StartGame() (*domain.Game, error) {
	uuid := service.repo.Create()
	domain, err := service.repo.Read(uuid)

	if err != nil {
		// domain.PrintBoard()
		return nil, err
	} else {
		return domain, nil
	}
}

func (service *Service) GetGame(uuid string) (*domain.Game, error) {
	domain, err := service.repo.Read(uuid)

	if err != nil {
		return nil, err
		// domain.PrintBoard()
		} else {
		return domain, nil
	}
}

func (*Service) CheckData(uuid string, new [3][3]int) bool{
 	return true
}


// func (*Service) CheckMove(*domain.Game) error {

// }

// func (service *Service) MakeMove(uuid string, new [3][3]int) (*domain.Game, error) {


func (service *Service) MakeMove(uuid string, x int, y int) (*domain.Game, error) {
	domainGame, err := service.repo.Read(uuid)

	if err != nil {
		return nil, err
	}

	_, err2 := domainGame.IsGameFinished()

	if err2 != nil {
		return nil, domain.ErrGameFinished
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

	service.repo.Update(uuid, domainGame)

	return domainGame, nil
}

// func (service *Service) MakeMove(uuid string, new [3][3]int) (*domain.Game, error) {
// 	domainGame, err := service.repo.Read(uuid)

// 	if err != nil {
// 		return nil, err
// 	}

// 	if domainGame.IsBoardFull() {
// 		return nil, domain.ErrMoveOnFullBoard
// 	}

// 	ok, err2, x, y := domainGame.ValidateBoard(new)

// 	if !ok {
// 		return nil, err2
// 	}

// 	_, err3 := domainGame.MakeMove(x, y, 2)
// 	if err3 != nil {
// 		return nil, err3
// 	}

// 	domainGame.EvaluateGame()

// 	service.repo.Update(uuid, domainGame)


// 	return domainGame, nil

// }

// func (*Service) aiMove(domain *domain.Game) {
// 	domain.NextMove(2)
// }

