package web

import (
	"fmt"
	"net/http"
	// "test/domain"
)

func NewWeb(s service) *Web{
	res :=  Web{
		service: s,
	}
	return &res
}

func (web *Web) RunWeb() {
	http.HandleFunc("/game/start", web.start)
	http.HandleFunc("/", web.move)

	http.ListenAndServe(":8090", nil)

	// fmt.Printf("%s", "Сервер запущен\n")
}

func (web *Web) start(w http.ResponseWriter, req *http.Request) {
	domain, err  := web.service.StartGame()
	if !err {
		// domain.PrintUuid()
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, domain.BoardText())
	}
	// fmt.Fprintf(w, "hello\n")
}

func (web *Web) move(w http.ResponseWriter, req *http.Request) {

}