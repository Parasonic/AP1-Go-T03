package datasource

import (
	"test/domain"
)


func domainDTOtoStorage(sg *storageGame, gameDTO *domain.GameDTO) {
	sg.uuid = gameDTO.UUID
	sg.field = gameDTO.Board
	sg.isFinished = gameDTO.IsFinished
	sg.winner = gameDTO.Winner
	sg.isDraw = gameDTO.IsDraw
}

func (sg *storageGame) gameDomainMapper() *domain.Game {
	res := domain.RemakeGame(sg.uuid, sg.field, sg.isFinished, sg.isDraw, sg.winner)
	return res
}