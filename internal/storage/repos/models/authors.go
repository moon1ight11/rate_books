package models

import (
	"time"

	"github.com/google/uuid"
)

type Author struct {
	ID          uuid.UUID 
	Surname     string   
	Name        string    
	Country     string    
	YearBorn    string   
	Description string    
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}
