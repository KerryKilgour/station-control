package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"station-control/internal/models"
)

// StationService handles business logic for stations
type StationService struct {
	db *gorm.DB
}

// NewStationService creates a new StationService
func NewStationService(db *gorm.DB) *StationService {
	return &StationService{db: db}
}

// GetStations retrieves all stations
func (s *StationService) GetStations() ([]models.Station, error) {
	var stations []models.Station
	if err := s.db.Find(&stations).Error; err != nil {
		logrus.Error("Failed to get stations:", err)
		return nil, err
	}
	return stations, nil
}

// GetStation retrieves a station by ID
func (s *StationService) GetStation(id uuid.UUID) (*models.Station, error) {
	var station models.Station
	if err := s.db.First(&station, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("station not found")
		}
		logrus.Error("Failed to get station:", err)
		return nil, err
	}
	return &station, nil
}

// CreateStation creates a new station
func (s *StationService) CreateStation(station *models.Station) error {
	if err := s.db.Create(station).Error; err != nil {
		logrus.Error("Failed to create station:", err)
		return err
	}
	logrus.Info("Station created:", station.ID)
	return nil
}

// UpdateStation updates an existing station
func (s *StationService) UpdateStation(id uuid.UUID, updates map[string]interface{}) error {
	if err := s.db.Model(&models.Station{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		logrus.Error("Failed to update station:", err)
		return err
	}
	logrus.Info("Station updated:", id)
	return nil
}

// DeleteStation deletes a station
func (s *StationService) DeleteStation(id uuid.UUID) error {
	if err := s.db.Delete(&models.Station{}, "id = ?", id).Error; err != nil {
		logrus.Error("Failed to delete station:", err)
		return err
	}
	logrus.Info("Station deleted:", id)
	return nil
}

// SendCommand sends a command to a station
func (s *StationService) SendCommand(stationID uuid.UUID, commandType string, parameters string) (*models.Command, error) {
	command := &models.Command{
		StationID:   stationID,
		CommandType: commandType,
		Parameters:  parameters,
	}
	if err := s.db.Create(command).Error; err != nil {
		logrus.Error("Failed to send command:", err)
		return nil, err
	}
	logrus.Info("Command sent to station:", stationID, "type:", commandType)
	return command, nil
}
