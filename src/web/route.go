package web

import (
	"net/http"
)


func (web *Web) RunWeb() {
	http.HandleFunc("/start", web.start)
	http.HandleFunc("GET /game/{UUID}", web.show)
	http.HandleFunc("GET /game/{UUID}/move", web.move)
	http.HandleFunc("POST /game/{UUID}/move", web.move)

	http.ListenAndServe(":8090", nil)
}