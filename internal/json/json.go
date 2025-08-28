package json

import (
	"encoding/json"
	"net/http"
)

type Status struct {
	Status string `json:"status"`
}

type DataResponse struct {
	*Status
	Data interface{} `json:"data"`
}

type ErrorResponse struct {
	*Status
	Message string `json:"message"`
}

func ResponseWithJson(w http.ResponseWriter, statusCode int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	enc := json.NewEncoder(w).Encode(data)
	return enc
}

func ReadJson(r *http.Request, v interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}

func ResponseError(w http.ResponseWriter, statusCode int, message string) error {
	response := &ErrorResponse{
		Status:  &Status{"error"},
		Message: message,
	}
	return ResponseWithJson(w, statusCode, response)
}
