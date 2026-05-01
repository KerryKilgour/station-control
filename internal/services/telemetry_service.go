package services

import (
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"station-control/internal/models"
)

// TelemetryService handles telemetry ingestion and station status updates.
type TelemetryService struct {
	db *gorm.DB
}

// NewTelemetryService creates a new TelemetryService.
func NewTelemetryService(db *gorm.DB) *TelemetryService {
	return &TelemetryService{db: db}
}

// PublishTelemetry stores telemetry for a station and updates its status.
func (s *TelemetryService) PublishTelemetry(stationID uuid.UUID, telemetryType, payload string) (*models.StationTelemetry, error) {
	telemetry := &models.StationTelemetry{
		StationID:     stationID,
		TelemetryType: telemetryType,
		Payload:       payload,
	}
	if err := s.db.Create(telemetry).Error; err != nil {
		logrus.Error("Failed to create telemetry record:", err)
		return nil, err
	}

	updates := map[string]interface{}{
		"last_telemetry_at": telemetry.ReceivedAt,
	}

	switch telemetryType {
	case "status":
		updates["status"] = payload
	case "heartbeat":
		updates["status"] = "online"
	case "maintenance":
		updates["status"] = "maintenance"
	}

	if err := s.db.Model(&models.Station{}).Where("id = ?", stationID).Updates(updates).Error; err != nil {
		logrus.WithField("station_id", stationID).Error("Failed to update station with telemetry:", err)
		return telemetry, err
	}

	logrus.WithFields(logrus.Fields{
		"station_id":     stationID,
		"telemetry_type": telemetryType,
	}).Info("Telemetry received")

	return telemetry, nil
}

// GetStationTelemetry returns telemetry records for a station.
func (s *TelemetryService) GetStationTelemetry(stationID uuid.UUID) ([]models.StationTelemetry, error) {
	var telemetry []models.StationTelemetry
	if err := s.db.Where("station_id = ?", stationID).Order("received_at desc").Find(&telemetry).Error; err != nil {
		logrus.Error("Failed to fetch station telemetry:", err)
		return nil, err
	}
	return telemetry, nil
}

// GetStationStatus returns current station status and metadata.
func (s *TelemetryService) GetStationStatus(stationID uuid.UUID) (*models.Station, error) {
	var station models.Station
	if err := s.db.First(&station, "id = ?", stationID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, err
		}
		logrus.Error("Failed to fetch station status:", err)
		return nil, err
	}
	return &station, nil
}
