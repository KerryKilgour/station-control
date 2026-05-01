package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Station represents a satellite ground station
type Station struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name      string    `json:"name" gorm:"not null"`
	Location  string    `json:"location"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Status    string    `json:"status" gorm:"default:'offline'"` // online, offline, maintenance
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate will set a UUID rather than numeric ID.
func (s *Station) BeforeCreate(tx *gorm.DB) error {
	s.ID = uuid.New()
	return nil
}

// Command represents a command sent to a station
type Command struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	StationID   uuid.UUID `json:"station_id" gorm:"type:uuid;not null"`
	CommandType string    `json:"command_type" gorm:"not null"`    // point, transmit, receive, etc.
	Parameters  string    `json:"parameters"`                      // JSON string of parameters
	Status      string    `json:"status" gorm:"default:'pending'"` // pending, executing, completed, failed
	Response    string    `json:"response"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Station     Station   `json:"station" gorm:"foreignKey:StationID"`
}

// BeforeCreate will set a UUID rather than numeric ID.
func (c *Command) BeforeCreate(tx *gorm.DB) error {
	c.ID = uuid.New()
	return nil
}

// User represents a system user
type User struct {
	ID       uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Username string    `json:"username" gorm:"unique;not null"`
	Password string    `json:"-" gorm:"not null"`          // hashed password
	Role     string    `json:"role" gorm:"default:'user'"` // admin, operator, user
}

// BeforeCreate will set a UUID rather than numeric ID.
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.ID = uuid.New()
	return nil
}
