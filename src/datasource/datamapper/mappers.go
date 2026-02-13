package datamapper

import (
	"local.com/domain/model"
	"local.com/datasource/datamodel"
)


func DomainDTOtoStorage(sg *datamodel.StorageGame, gameDTO *model.GameDTO) {
	sg.Uuid = gameDTO.UUID
	sg.Field = gameDTO.Board
	sg.IsFinished = gameDTO.IsFinished
	sg.Winner = gameDTO.Winner
	sg.IsDraw = gameDTO.IsDraw
}