package ports

import (
	"errors"
	"notarisapp/domain/entities"

	"gorm.io/gorm"
)

type LoggingRepository struct {
	gorm *gorm.DB
}

func NewLoggingRepository(gormDB *gorm.DB) (*LoggingRepository, error) {
	return &LoggingRepository{
		gorm: gormDB,
	}, nil
}

func (logRepo *LoggingRepository) SaveDeviceLog(userID uint, deviceData map[string]interface{}) error {
	// Validate if user exists - langsung pake entities.User
	var user entities.User
	if err := logRepo.gorm.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	// Extract data from deviceData
	deviceInfoMap := make(entities.JSONB)
	if deviceInfo, ok := deviceData["device_info"]; ok {
		deviceInfoMap = deviceInfo.(entities.JSONB)
	}

	os := ""
	if osVal, ok := deviceData["os"]; ok {
		os = osVal.(string)
	}

	timestamp := int64(0)
	if tsVal, ok := deviceData["timestamp"]; ok {
		timestamp = tsVal.(int64)
	}

	// Build metadata
	metadata := make(entities.JSONB)

	deviceType := ""
	if dt, ok := deviceInfoMap["type"]; ok {
		deviceType = dt.(string)
	}

	icon := getIconByDeviceType(deviceType)

	status := entities.StatusAccepted
	if statusVal, ok := deviceData["status"]; ok {
		if statusVal.(string) == "rejected" {
			status = entities.StatusRejected
		}
	}

	metadata["device_type"] = deviceType
	metadata["icon"] = icon
	metadata["status"] = status

	if extraMeta, ok := deviceData["metadata"]; ok {
		if metaMap, ok := extraMeta.(map[string]interface{}); ok {
			for k, v := range metaMap {
				metadata[k] = v
			}
		}
	}

	deviceLog := entities.DeviceLog{
		UserID:     userID,
		DeviceInfo: deviceInfoMap,
		OS:         os,
		Timestamp:  timestamp,
		Metadata:   metadata,
	}

	return logRepo.gorm.Create(&deviceLog).Error
}

func (logRepo *LoggingRepository) GetDeviceLogsByUserID(userID uint) ([]map[string]interface{}, error) {
	var user entities.User
	if err := logRepo.gorm.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	var logs []entities.DeviceLog
	err := logRepo.gorm.Where("user_id = ?", userID).
		Preload("User").
		Order("timestamp DESC").
		Find(&logs).Error
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, len(logs))
	for i, log := range logs {
		result[i] = map[string]interface{}{
			"id":      log.ID,
			"user_id": log.UserID,
			"user": map[string]interface{}{
				"id":          log.User.ID,
				"username":    log.User.Username,
				"email":       log.User.Email,
				"is_verified": log.User.IsVerified,
				"created_at":  log.User.CreatedAt,
			},
			"device_info": log.DeviceInfo,
			"os":          log.OS,
			"timestamp":   log.Timestamp,
			"metadata":    log.Metadata,
		}
	}

	return result, nil
}

func (logRepo *LoggingRepository) GetAllDeviceLogs() ([]map[string]interface{}, error) {
	var logs []entities.DeviceLog
	err := logRepo.gorm.
		Preload("User").
		Order("timestamp DESC").
		Find(&logs).Error
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, len(logs))
	for i, log := range logs {
		result[i] = map[string]interface{}{
			"id":      log.ID,
			"user_id": log.UserID,
			"user": map[string]interface{}{
				"id":          log.User.ID,
				"username":    log.User.Username,
				"email":       log.User.Email,
				"is_verified": log.User.IsVerified,
				"created_at":  log.User.CreatedAt,
			},
			"device_info": log.DeviceInfo,
			"os":          log.OS,
			"timestamp":   log.Timestamp,
			"metadata":    log.Metadata,
		}
	}

	return result, nil
}

func getIconByDeviceType(deviceType string) string {
	switch deviceType {
	case "mobile":
		return "📱"
	case "desktop":
		return "💻"
	case "tablet":
		return "📟"
	case "laptop":
		return "🖥️"
	default:
		return "🔌"
	}
}
