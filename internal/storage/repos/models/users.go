package models

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	Id        uuid.UUID
	Name      string
	Email     string
	Pass      string
	Role      Role
	CreatedAt time.Time
	UpdatedAt *time.Time
}
