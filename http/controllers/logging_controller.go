package controllers

import (
	"encoding/json"
	"net/http"
	"notarisapp/services"
)

type LoggingController struct {
	loggingService *services.LoggingService
}

func NewLoggingController(loggingService *services.LoggingService) *LoggingController {
	return &LoggingController{
		loggingService: loggingService,
	}
}

func (logC *LoggingController) DeviceLogging(w http.ResponseWriter, r *http.Request) {
	type DeviceLogRequest struct {
		UserID     uint   `json:"user_id"`
		DeviceInfo string `json:"device_info"`
		OS         string `json:"os"`
		Timestamp  int64  `json:"timestamp"`
	}
	var req DeviceLogRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	err = logC.loggingService.SaveDeviceLog(req.UserID, req.DeviceInfo, req.OS, req.Timestamp)
	if err != nil {
		http.Error(w, "Failed to save device log", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"message": "Device log saved successfully",
	}
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (logC *LoggingController) GetDeviceLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := logC.loggingService.GetAllDeviceLogs()
	if err != nil {
		http.Error(w, "Failed to retrieve device logs", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}
