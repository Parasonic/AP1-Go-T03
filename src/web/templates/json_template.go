package templates

import (
	"net/http"
	"local.com/domain/model"
	"encoding/json"
)


func ShowTemplateApi(game *model.Game, w http.ResponseWriter) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    
    dto := game.DomainDTO()
    
    if err := json.NewEncoder(w).Encode(dto); err != nil {
        http.Error(w, "Ошибка сериализации JSON", http.StatusInternalServerError)
        return
    }
}