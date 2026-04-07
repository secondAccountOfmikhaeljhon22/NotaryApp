package entities

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type DeviceLog struct {
	ID         uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint   `gorm:"not null;index;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user_id"`
	DeviceInfo JSONB  `gorm:"type:jsonb;not null" json:"device_info"`
	OS         string `gorm:"type:varchar(100);not null" json:"os"`
	Timestamp  int64  `gorm:"not null;index" json:"timestamp"`
	Metadata   JSONB  `gorm:"type:jsonb" json:"metadata"`

	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan JSONB: %v", value)
	}

	return json.Unmarshal(bytes, j)
}

const (
	StatusAccepted = "accepted"
	StatusRejected = "rejected"
)
