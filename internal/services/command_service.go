package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"station-control/internal/models"
)

// CommandService handles business logic for commands
type CommandService struct {
	db *gorm.DB
}

// NewCommandService creates a new CommandService
func NewCommandService(db *gorm.DB) *CommandService {
	return &CommandService{db: db}
}

// GetCommands retrieves all commands
func (s *CommandService) GetCommands() ([]models.Command, error) {
	var commands []models.Command
	if err := s.db.Preload("Station").Find(&commands).Error; err != nil {
		logrus.Error("Failed to get commands:", err)
		return nil, err
	}
	return commands, nil
}

// GetCommand retrieves a command by ID
func (s *CommandService) GetCommand(id uuid.UUID) (*models.Command, error) {
	var command models.Command
	if err := s.db.Preload("Station").First(&command, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("command not found")
		}
		logrus.Error("Failed to get command:", err)
		return nil, err
	}
	return &command, nil
}

// UpdateCommandStatus updates the status of a command
func (s *CommandService) UpdateCommandStatus(id uuid.UUID, status string, response string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if response != "" {
		updates["response"] = response
	}
	if err := s.db.Model(&models.Command{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		logrus.Error("Failed to update command status:", err)
		return err
	}
	logrus.Info("Command status updated:", id, "status:", status)
	return nil
}
