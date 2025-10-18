package utils

import (
	"encoding/json"
	"net/http"
)

// Response represents standard API response structure
type Response struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SendJSON sends JSON response
func SendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// SendSuccess sends success response
func SendSuccess(w http.ResponseWriter, message string, data interface{}) {
	response := Response{
		Status:  http.StatusOK,
		Message: message,
		Data:    data,
	}
	SendJSON(w, http.StatusOK, response)
}

// SendError sends error response
func SendError(w http.ResponseWriter, status int, message string) {
	response := Response{
		Status:  status,
		Message: "Error",
		Error:   message,
	}
	SendJSON(w, status, response)
}

// SendCreated sends created response (201)
func SendCreated(w http.ResponseWriter, message string, data interface{}) {
	response := Response{
		Status:  http.StatusCreated,
		Message: message,
		Data:    data,
	}
	SendJSON(w, http.StatusCreated, response)
}
