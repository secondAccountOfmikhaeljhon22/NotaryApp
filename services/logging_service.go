package services

import (
	"notarisapp/domain/entities"
	ports "notarisapp/ports/repo"
	"strings"
)

type LoggingService struct {
	repo *ports.LoggingRepository
}

func NewLoggingService(repo *ports.LoggingRepository) *LoggingService {
	return &LoggingService{
		repo: repo,
	}
}

func (logS *LoggingService) SaveDeviceLog(userID uint, deviceInfo string, os string, timestamp int64) error {
	// Build device info as JSONB
	deviceInfoMap := make(entities.JSONB)
	deviceInfoMap["name"] = deviceInfo

	// Auto-detect device type from OS or device info
	deviceType := logS.detectDeviceType(deviceInfo, os)
	deviceInfoMap["type"] = deviceType

	// Prepare device data with default status = accepted
	deviceData := map[string]interface{}{
		"device_info": deviceInfoMap,
		"os":          os,
		"timestamp":   timestamp,
		"status":      entities.StatusAccepted, // default: accepted
		"metadata": map[string]interface{}{
			"device_type": deviceType,
			"icon":        logS.GetDeviceIcon(deviceType),
		},
	}

	return logS.repo.SaveDeviceLog(userID, deviceData)
}

func (logS *LoggingService) SaveDeviceLogWithStatus(userID uint, deviceInfo string, os string, timestamp int64, status string) error {
	// Build device info as JSONB
	deviceInfoMap := make(entities.JSONB)
	deviceInfoMap["name"] = deviceInfo

	// Auto-detect device type
	deviceType := logS.detectDeviceType(deviceInfo, os)
	deviceInfoMap["type"] = deviceType

	// Prepare device data with custom status
	deviceData := map[string]interface{}{
		"device_info": deviceInfoMap,
		"os":          os,
		"timestamp":   timestamp,
		"status":      status, // "accepted" or "rejected"
		"metadata": map[string]interface{}{
			"device_type": deviceType,
			"icon":        logS.GetDeviceIcon(deviceType),
		},
	}

	return logS.repo.SaveDeviceLog(userID, deviceData)
}

func (logS *LoggingService) GetDeviceIcon(deviceType string) string {
	switch deviceType {
	case "mobile":
		return "📱 Mobile Device"
	case "desktop":
		return "💻 Desktop Computer"
	case "tablet":
		return "📟 Tablet"
	case "laptop":
		return "🖥️ Laptop"
	default:
		return "🔌 Unknown Device"
	}
}

func (logS *LoggingService) detectDeviceType(deviceInfo, os string) string {
	// Simple detection logic
	deviceInfoLower := strings.ToLower(deviceInfo)
	osLower := strings.ToLower(os)

	if strings.Contains(deviceInfoLower, "iphone") ||
		strings.Contains(deviceInfoLower, "android") ||
		strings.Contains(osLower, "ios") ||
		strings.Contains(osLower, "android") {
		return "mobile"
	}

	if strings.Contains(deviceInfoLower, "ipad") ||
		strings.Contains(deviceInfoLower, "tablet") {
		return "tablet"
	}

	if strings.Contains(deviceInfoLower, "laptop") ||
		strings.Contains(deviceInfoLower, "macbook") ||
		strings.Contains(deviceInfoLower, "thinkpad") {
		return "laptop"
	}

	return "desktop"
}

func (logS *LoggingService) GetDeviceLogsByUser(userID uint) ([]map[string]interface{}, error) {
	return logS.repo.GetDeviceLogsByUserID(userID)
}

func (logS *LoggingService) GetAllDeviceLogs() ([]map[string]interface{}, error) {
	return logS.repo.GetAllDeviceLogs()
}
