package service

import "test/domain"

// "test/domain"

func NewService(bd repo) *Service{
	service := Service{
		repo: bd,
	}
	return &service
}

func (service *Service) StartGame() (*domain.Game, bool) {
	uuid := service.repo.Create()
	domain, err := service.repo.Read(uuid)

	if !err {
		// domain.PrintBoard()
		return domain, false
	} else {
		return nil, true
	}
}

func (*Service) MakeMove(uuid string, coordinates [2]int) {

}

func (*Service) aiMove(uuid string) {

}

