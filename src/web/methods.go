package web

import (
	"fmt"
	"net/http"
	"test/domain"

	// "test/domain"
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

	w.WriteHeader(http.StatusOK)
	content := domain.BoardText()
	content += "\n" + "Invoke-WebRequest -Uri \"http://localhost:8090/game/" + uuid + "\" -Method GET -UseBasicParsing"

	keys := req.URL.Query()
	content += fmt.Sprintf("\n%s", keys)
	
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
	x := req.URL.Query().Get("x")
	y := req.URL.Query().Get("y")

	// err2 := web.checkKey(board)
	// if err2 != nil {
	// 	http.Error(w, fmt.Sprintf("Ошибка: %v", err2), http.StatusNotFound)
	// 	return
	// }

	// field := web.convertBoard(board)

	// domain, err3 := web.service.MakeMove(uuid, field)


	domain, err3 := web.service.MakeMove(uuid, x, y)

	if err3 != nil {
		http.Error(w, fmt.Sprintf("Ошибка: %v", err3), http.StatusNotFound)
		return
	}

	var content string
	// content += "=== Матрица из запроса ===\n"
    // content += web.printBoard(field) + "\n"
    content += "=== Текущее поле ===\n"
    content += domain.BoardText()

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, content)

}

func (web *Web) convertCoordinats(x string, y string) (int, int, error) {
	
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