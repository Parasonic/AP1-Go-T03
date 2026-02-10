package web

import (
	"fmt"
	"net/http"
	"test/domain"
	"strconv"
	"strings"
)

func NewWeb(s service) *Web{
	res :=  Web{
		service: s,
	}
	return &res
}

func (web *Web) RunWeb() {
	http.HandleFunc("/start", web.start)
	http.HandleFunc("GET /game/{UUID}", web.show)
	http.HandleFunc("GET /game/{UUID}/move", web.move)
	http.HandleFunc("POST /game/{UUID}/move", web.move)

	http.ListenAndServe(":8090", nil)

	// fmt.Printf("%s", "Сервер запущен\n")
}

func (web *Web) start(w http.ResponseWriter, req *http.Request) {
	domain, err := web.service.StartGame()
	if err == nil {
		uuid := domain.GetUuid()
        http.Redirect(w, req, fmt.Sprintf("/game/%s", uuid), http.StatusSeeOther) 
	} else {
		// http.Error(w, "Ошибка старта игры", http.StatusInternalServerError)
		http.Error(w, fmt.Sprintf("Ошибка старта игры: %v", err), http.StatusInternalServerError)
	}
}

func (web *Web) show(w http.ResponseWriter, req *http.Request) {
	uuid := req.PathValue("UUID")
	if uuid == "" {
		http.Error(w, "UUID не найден в пути", http.StatusBadRequest)
        return
	} 

	domain, err := web.service.GetGame(uuid)
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	content := `<pre style="font-family: monospace; white-space: pre-wrap;">`	
	content += web.showTemplate(domain)

	fmt.Fprintf(w, content)
}

func (web *Web) move(w http.ResponseWriter, req *http.Request) {
	uuid := req.PathValue("UUID")
	if uuid == "" {
		http.Error(w, "UUID не найден в пути", http.StatusBadRequest)
        return
	}

	_, err := web.service.GetGame(uuid)
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка: %v", err), http.StatusNotFound)
		return
	} 

	// board := req.URL.Query().Get("board")  // ?board=000X000000000000
	key1 := req.URL.Query().Get("x")
	key2 := req.URL.Query().Get("y")

	// err2 := web.checkKey(board)
	// if err2 != nil {
	// 	http.Error(w, fmt.Sprintf("Ошибка: %v", err2), http.StatusNotFound)
	// 	return
	// }

	// field := web.convertBoard(board)

	// domain, err3 := web.service.MakeMove(uuid, field)

	x, y, err2 := web.convertCoordinats(key1, key2)
	if err2 != nil {
		http.Error(w, fmt.Sprintf("Ошибка: %v", err2), http.StatusNotFound)
		return
	}

	_, err3 := web.service.MakeMove(uuid, x, y)
	if err3 != nil {
		http.Error(w, fmt.Sprintf("Ошибка: %v", err3), http.StatusNotFound)
		return
	}

	// var content string
	// // content += "=== Матрица из запроса ===\n"
    // // content += web.printBoard(field) + "\n"
    // content += "=== Текущее поле ===\n"
    // content += domain.BoardText()

	// w.WriteHeader(http.StatusOK)
	// fmt.Fprintf(w, content)




	http.Redirect(w, req, fmt.Sprintf("/game/%s", uuid), http.StatusSeeOther) 

}

func (web *Web) convertCoordinats(x string, y string) (int, int, error) {
	res1, err := strconv.Atoi(x)
	if err != nil {
		return -1, -1, err
	}

	res2, err2 := strconv.Atoi(y)
	if err2 != nil {
		return -1, -1, err2
	}

	return res1, res2, nil
}

func (web *Web) convertBoard(param string) [3][3]int {
	var field [3][3]int

	for i := 0; i < 3; i++ { 
        for j := 0; j < 3; j++ {  
            idx := i*3 + j           
            s := param[idx : idx+1]  
            num, _ := strconv.Atoi(s)  
            field[i][j] = num 
        }
    }

	return field
}

func (web *Web) checkKey(board string) error {
	if board == "" {
        // http.Error(w, "Поле board обязательно", http.StatusBadRequest)
        return domain.ErrInvalidData
    }
    if len(board) != 9 {
        // http.Error(w, "Поле должно быть 9 символов", http.StatusBadRequest)
        return domain.ErrInvalidData
    }
	return nil
}

func (web *Web) printBoard(field [3][3]int) string {
    var sb strings.Builder
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            fmt.Fprintf(&sb, "%d ", field[i][j])
        }
        sb.WriteString("\n")
    }
    return sb.String()
}

func (web *Web) showTemplate(game *domain.Game) string {
    var res string
    dto := game.ToData()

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
	res += "\n" + "Invoke-WebRequest -Uri \"http://localhost:8090/game/" + dto.UUID + "\"move?x=1&y=1 -Method GET -UseBasicParsing\""
	res += "\n" + "curl -X GET \"http://localhost:8090/game/" + dto.UUID + "\""
	res += "\n" + "curl -X GET \"http://localhost:8090/game/" + dto.UUID + "/move?x=1&y=1\""
    return res
}