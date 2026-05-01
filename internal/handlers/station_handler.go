package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"station-control/internal/models"
	"station-control/internal/services"
)

// StationHandler handles station HTTP requests
type StationHandler struct {
	stationService   *services.StationService
	commandProcessor *services.CommandProcessor
}

// NewStationHandler creates a new StationHandler
func NewStationHandler(stationService *services.StationService, commandProcessor *services.CommandProcessor) *StationHandler {
	return &StationHandler{stationService: stationService, commandProcessor: commandProcessor}
}

// GetStations retrieves all stations
func (h *StationHandler) GetStations(c *gin.Context) {
	stations, err := h.stationService.GetStations()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stations)
}

// CreateStationRequest represents a create station request
type CreateStationRequest struct {
	Name      string  `json:"name" binding:"required"`
	Location  string  `json:"location"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// CreateStation creates a new station
func (h *StationHandler) CreateStation(c *gin.Context) {
	var req CreateStationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	station := &models.Station{
		Name:      req.Name,
		Location:  req.Location,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Status:    "offline",
	}

	if err := h.stationService.CreateStation(station); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, station)
}

// GetStation retrieves a station by ID
func (h *StationHandler) GetStation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid station ID"})
		return
	}

	station, err := h.stationService.GetStation(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, station)
}

// UpdateStationRequest represents an update station request
type UpdateStationRequest struct {
	Name      string  `json:"name"`
	Location  string  `json:"location"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Status    string  `json:"status"`
}

// UpdateStation updates an existing station
func (h *StationHandler) UpdateStation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid station ID"})
		return
	}

	var req UpdateStationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Location != "" {
		updates["location"] = req.Location
	}
	if req.Latitude != 0 {
		updates["latitude"] = req.Latitude
	}
	if req.Longitude != 0 {
		updates["longitude"] = req.Longitude
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	if err := h.stationService.UpdateStation(id, updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Station updated successfully"})
}

// DeleteStation deletes a station
func (h *StationHandler) DeleteStation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid station ID"})
		return
	}

	if err := h.stationService.DeleteStation(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Station deleted successfully"})
}

// SendCommandRequest represents a send command request
type SendCommandRequest struct {
	CommandType string `json:"command_type" binding:"required"`
	Parameters  string `json:"parameters"`
}

// SendCommand sends a command to a station
func (h *StationHandler) SendCommand(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid station ID"})
		return
	}

	var req SendCommandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	command, err := h.stationService.SendCommand(id, req.CommandType, req.Parameters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.commandProcessor.EnqueueCommand(command)

	c.JSON(http.StatusCreated, command)
}
