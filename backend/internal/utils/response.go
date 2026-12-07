package utils

import (
	"encoding/json"
	"net/http"
)

// Response: API er sob JSON response er ek i gothon
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

// JSON: status code ar header shoho JSON response likhe
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// Success: success response likhe
func Success(w http.ResponseWriter, status int, message string, data interface{}) {
	JSON(w, status, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error: error response likhe
func Error(w http.ResponseWriter, status int, message string, errors interface{}) {
	JSON(w, status, Response{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}
