package services

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"station-control/internal/models"
)

// CommandProcessor processes enqueued commands asynchronously.
type CommandProcessor struct {
	db     *gorm.DB
	queue  chan uuid.UUID
	ticker *time.Ticker
	stop   chan struct{}
}

// NewCommandProcessor creates a new CommandProcessor.
func NewCommandProcessor(db *gorm.DB) *CommandProcessor {
	return &CommandProcessor{
		db:     db,
		queue:  make(chan uuid.UUID, 200),
		ticker: time.NewTicker(10 * time.Second),
		stop:   make(chan struct{}),
	}
}

// Start begins processing commands and periodically loads pending work.
func (p *CommandProcessor) Start() {
	go func() {
		p.loadPendingCommands()
		for {
			select {
			case id := <-p.queue:
				p.processCommand(id)
			case <-p.ticker.C:
				p.loadPendingCommands()
			case <-p.stop:
				logrus.Info("Command processor stopping")
				p.ticker.Stop()
				return
			}
		}
	}()
}

// Stop stops the processor.
func (p *CommandProcessor) Stop() {
	close(p.stop)
}

// EnqueueCommand enqueues a command for asynchronous execution.
func (p *CommandProcessor) EnqueueCommand(command *models.Command) {
	select {
	case p.queue <- command.ID:
		logrus.WithFields(logrus.Fields{
			"command_id": command.ID,
			"station_id": command.StationID,
		}).Info("Command queued for processing")
	default:
		logrus.WithFields(logrus.Fields{
			"command_id": command.ID,
			"station_id": command.StationID,
		}).Warn("Command queue is full, processing directly")
		go p.processCommand(command.ID)
	}
}

func (p *CommandProcessor) loadPendingCommands() {
	var pending []models.Command
	if err := p.db.Where("status = ?", "pending").Find(&pending).Error; err != nil {
		logrus.Error("Failed to load pending commands:", err)
		return
	}

	for _, command := range pending {
		select {
		case p.queue <- command.ID:
			logrus.WithField("command_id", command.ID).Info("Enqueued pending command")
		default:
			logrus.WithField("command_id", command.ID).Warn("Pending command queue full")
		}
	}
}

func (p *CommandProcessor) processCommand(id uuid.UUID) {
	var command models.Command
	if err := p.db.Preload("Station").First(&command, "id = ?", id).Error; err != nil {
		logrus.WithField("command_id", id).Error("Failed to load command for processing:", err)
		return
	}

	if command.Status != "pending" {
		return
	}

	if err := p.db.Model(&command).Updates(map[string]interface{}{
		"status":     "executing",
		"started_at": time.Now(),
	}).Error; err != nil {
		logrus.WithField("command_id", id).Error("Failed to update command to executing:", err)
		return
	}

	logrus.WithFields(logrus.Fields{
		"command_id":   command.ID,
		"station_id":   command.StationID,
		"command_type": command.CommandType,
	}).Info("Processing command")

	// Simulate execution time for the command, then persist results.
	time.Sleep(2 * time.Second)

	response := fmt.Sprintf("%s command executed at %s", command.CommandType, time.Now().Format(time.RFC3339))
	status := "completed"
	if err := p.db.Model(&command).Updates(map[string]interface{}{
		"status":       status,
		"response":     response,
		"completed_at": time.Now(),
	}).Error; err != nil {
		logrus.WithField("command_id", id).Error("Failed to complete command:", err)
		return
	}

	logrus.WithFields(logrus.Fields{
		"command_id": id,
		"status":     status,
	}).Info("Command completed")

	if command.StationID != uuid.Nil {
		stationUpdates := map[string]interface{}{"status": "online"}
		if command.CommandType == "maintenance" {
			stationUpdates["status"] = "maintenance"
		}
		if err := p.db.Model(&models.Station{}).Where("id = ?", command.StationID).Updates(stationUpdates).Error; err != nil {
			logrus.WithField("station_id", command.StationID).Error("Failed to update station status after command execution:", err)
		}
	}
}
