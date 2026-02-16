package webmodel

import (
	"fmt"
	"net/http"
	"strconv"
	"local.com/web/templates"
	"local.com/web/webinterface"
)

func NewWeb(s webinterface.Service) *Web {
	res := Web{
		service: s,
	}
	return &res
}

func (web *Web) Start(w http.ResponseWriter, req *http.Request) {
	domain, err := web.service.StartGame()
	if err == nil {
		uuid := domain.GetUuid()
		http.Redirect(w, req, fmt.Sprintf("/game/%s", uuid), http.StatusSeeOther)
	} else {
		http.Error(w, fmt.Sprintf("Ошибка старта игры: %v", err), http.StatusInternalServerError)
	}
}

func (web *Web) Show(w http.ResponseWriter, req *http.Request) {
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

	format := req.URL.Query().Get("format")
	if format == "json" {
		templates.ShowTemplateApi(domain, w)
	} else {
		templates.ShowTemplate(domain, w)
	}
}

func (web *Web) Move(w http.ResponseWriter, req *http.Request) {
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

	key1 := req.URL.Query().Get("x")
	key2 := req.URL.Query().Get("y")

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

	domain, err := web.service.GetGame(uuid)
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка: %v", err), http.StatusNotFound)
		return
	}

	format := req.URL.Query().Get("format")
	if format == "json" {
		templates.ShowTemplateApi(domain, w)
	} else {
		// templates.ShowTemplate(domain, w)
		http.Redirect(w, req, fmt.Sprintf("/game/%s", uuid), http.StatusSeeOther)
	}

	// http.Redirect(w, req, fmt.Sprintf("/game/%s", uuid), http.StatusSeeOther)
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