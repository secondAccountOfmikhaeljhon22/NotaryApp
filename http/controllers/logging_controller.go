package controllers

import "net/http"

type LoggingController struct {
}

func NewLoggingController() *LoggingController {
	return &LoggingController{}
}

func (logC *LoggingController) DeviceLogging(w http.ResponseWriter, r *http.Request) {

}
