package routes


import (
	"local.com/web/webmodel"
	"net/http"
)


func RunWeb(web *webmodel.Web) {
	http.HandleFunc("/start", web.Start)
	http.HandleFunc("GET /game/{UUID}", web.Show)
	http.HandleFunc("POST /game/{UUID}/move", web.Move)

	http.ListenAndServe(":8090", nil)
}
