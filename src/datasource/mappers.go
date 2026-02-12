package datasource

import (
	"local.com/domain/model"
)


func domainDTOtoStorage(sg *storageGame, gameDTO *model.GameDTO) {
	sg.uuid = gameDTO.UUID
	sg.field = gameDTO.Board
	sg.isFinished = gameDTO.IsFinished
	sg.winner = gameDTO.Winner
	sg.isDraw = gameDTO.IsDraw
}

func (sg *storageGame) gameDomainMapper() *model.Game {
	res := model.RemakeGame(sg.uuid, sg.field, sg.isFinished, sg.isDraw, sg.winner)
	return res
}