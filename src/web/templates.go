package web

import (
	"fmt"
	"strconv"
	"test/domain"
)


func (web *Web) showTemplate(game *domain.Game) string {
	var res string
	dto := game.DomainDTO()

	res += "UUID: " + dto.UUID + "\n"
	res += "Is draw: " + strconv.FormatBool(dto.IsDraw) + "\n"
	res += "Is finished: " + strconv.FormatBool(dto.IsFinished) + "\n"
	res += "Winner: " + strconv.FormatInt(int64(dto.Winner), 10) + "\n"

	res += "<table border='1' style='border-collapse:collapse;font-family:monospace;font-size:12px;'>"
	for x := 0; x < 3; x++ {
		res += "<tr>"
		for y := 0; y < 3; y++ {
			cell := dto.Board[x][y]
			res += "<td style='width:30px;height:30px;text-align:center;'>"

			if cell == 0 {
				res += fmt.Sprintf(
					`<a href="/game/%s/move?x=%d&y=%d">%d</a>`,
					dto.UUID, x, y, cell)
			} else {
				res += fmt.Sprintf("%d", cell)
			}
			res += "</td>"
		}
		res += "</tr>\n"
	}
	res += "</table>"
	res += "\n" + `<a href="/start">Новая игра</a>`
	res += "\n" + "Invoke-WebRequest -Uri \"http://localhost:8090/game/" + dto.UUID + "\" -Method GET -UseBasicParsing\""
	res += "\n" + "Invoke-WebRequest -Uri \"http://localhost:8090/game/" + dto.UUID + "/move?x=1&y=1 -Method GET -UseBasicParsing\""
	res += "\n" + "curl -X GET \"http://localhost:8090/game/" + dto.UUID + "\""
	res += "\n" + "curl -X GET \"http://localhost:8090/game/" + dto.UUID + "/move?x=1&y=1\""
	return res
}