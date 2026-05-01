package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"station-control/internal/services"
)

// CommandHandler handles command HTTP requests
type CommandHandler struct {
	commandService *services.CommandService
}

// NewCommandHandler creates a new CommandHandler
func NewCommandHandler(commandService *services.CommandService) *CommandHandler {
	return &CommandHandler{commandService: commandService}
}

// GetCommands retrieves all commands
func (h *CommandHandler) GetCommands(c *gin.Context) {
	commands, err := h.commandService.GetCommands()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, commands)
}

// GetCommand retrieves a command by ID
func (h *CommandHandler) GetCommand(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid command ID"})
		return
	}

	command, err := h.commandService.GetCommand(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, command)
}
