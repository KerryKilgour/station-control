package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"station-control/internal/services"
)

// TelemetryHandler handles telemetry ingestion and status endpoints.
type TelemetryHandler struct {
	telemetryService *services.TelemetryService
}

// NewTelemetryHandler creates a new TelemetryHandler.
func NewTelemetryHandler(telemetryService *services.TelemetryService) *TelemetryHandler {
	return &TelemetryHandler{telemetryService: telemetryService}
}

// PublishTelemetryRequest represents a telemetry publish request.
type PublishTelemetryRequest struct {
	Type    string `json:"type" binding:"required"`
	Payload string `json:"payload"`
}

// PublishTelemetry ingests telemetry for a station.
func (h *TelemetryHandler) PublishTelemetry(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid station ID"})
		return
	}

	var req PublishTelemetryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	telemetry, err := h.telemetryService.PublishTelemetry(id, req.Type, req.Payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to ingest telemetry"})
		return
	}

	c.JSON(http.StatusCreated, telemetry)
}

// GetTelemetry returns telemetry history for a station.
func (h *TelemetryHandler) GetTelemetry(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid station ID"})
		return
	}

	records, err := h.telemetryService.GetStationTelemetry(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch telemetry"})
		return
	}

	c.JSON(http.StatusOK, records)
}

// GetStationStatus returns the current status for a station.
func (h *TelemetryHandler) GetStationStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid station ID"})
		return
	}

	station, err := h.telemetryService.GetStationStatus(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Station not found"})
		return
	}

	c.JSON(http.StatusOK, station)
}
