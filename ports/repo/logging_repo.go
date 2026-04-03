package ports

import (
	"gorm.io/gorm"
)

type LoggingPort struct {
	db *gorm.DB
}

func NewLoggingPort(db *gorm.DB) *LoggingPort {
	return &LoggingPort{db: db}
}

func (logPort *LoggingPort) SaveDeviceLog(userID uint, deviceInfo string) error {
	// Implement the logic to save device logs to the database
	// boilerplate is null, you can implement it as needed
	return nil
}
