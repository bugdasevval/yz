package utils

import (
	"encoding/json"
	"gocode/models"
	"net/http"
)

type ErrorBody struct {
	Error  string `json:"error"`
	Status int    `json:"status"`
}

func RespondWithError(err error, w http.ResponseWriter, statusCode int) string {
	body := ErrorBody{
		Error:  err.Error(),
		Status: statusCode,
	}
	content, _ := json.Marshal(body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(content)

	return string(content)
}
func RespondWithSuccess(response interface{}, w http.ResponseWriter) string {

	content, _ := json.Marshal(response)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(content)

	return string(content)
}

// )

func SendError(w http.ResponseWriter, status int, error models.Error) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(error)
}

func SendSuccess(w http.ResponseWriter, data interface{}) { //boş interface olarak bilinir. Herhangi bir tipteki değeri kabul edebilir.
	json.NewEncoder(w).Encode(data)
}
