package templates

import (
	"fmt"
	"strconv"
	"net/http"
	"local.com/domain/model"
)


func ShowTemplate(game *model.Game, w http.ResponseWriter) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    
    res := `<pre style="font-family: monospace; white-space: pre-wrap;">`
    dto := game.DomainDTO()
    
    res += "UUID: " + dto.UUID + "\n"
    res += "Is draw: " + strconv.FormatBool(dto.IsDraw) + "\n"
    res += "Is finished: " + strconv.FormatBool(dto.IsFinished) + "\n"
    res += "Winner: " + strconv.FormatInt(int64(dto.Winner), 10) + "\n"
    
    res += "<table border='1' style='border-collapse:collapse;font-family:monospace;font-size:14px;'>"
    for x := 0; x < 3; x++ {
        res += "<tr>"
        for y := 0; y < 3; y++ {
            cell := dto.Board[x][y]
            res += "<td style='width:30px;height:30px;text-align:center;'>"
            
            if cell == 0 {
                res += fmt.Sprintf(`
						<form method="POST" action="/game/%s/move?x=%d&y=%d" style="margin:0;display:inline;">
							<button type="submit" style="
								width:100%%;
								height:100%%;
								background:none;
								border:none;
								cursor:pointer;
								font-family:monospace;
								font-size:16px;
								color:blue;
								text-decoration:underline;
							">%d</button>
						</form>`,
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
    

	// res += "\n" + "Invoke-WebRequest -Uri \"http://localhost:8090/game/" + dto.UUID + "?format=json\" -Method GET -UseBasicParsing"
	// res += "\n" + "Invoke-WebRequest -Uri \"http://localhost:8090/game/" + dto.UUID + "/move?x=1&y=1\" -Method POST -UseBasicParsing"
	res += "\n\n" + "curl -X GET \"http://localhost:8090/game/" + dto.UUID + "?format=json\""
	res += "\n" + "curl -X POST \"http://localhost:8090/game/" + dto.UUID + "/move?x=1&y=1&format=json\""
    
    fmt.Fprintf(w, "%s", res)
}