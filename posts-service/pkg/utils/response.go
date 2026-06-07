package utils

import (
	"encoding/json"
	"net/http"
)

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func Created(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusCreated, map[string]interface{}{"status": "success", "data": data})
}

func Success(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusOK, map[string]interface{}{"status": "success", "data": data})
}

func Error(w http.ResponseWriter, status int, data interface{}) {
	JSON(w, status, map[string]interface{}{"status": "fail", "data": data})
}

func ServerError(w http.ResponseWriter, status int, data interface{}) {
	JSON(w, status, map[string]interface{}{"status": "error", "data": data})
}
