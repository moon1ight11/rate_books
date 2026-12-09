package authservice

import (
	"regexp"
	"time"
)

const (
	bcryptCost     = 12
	jwtTTL         = 24 * time.Hour
	csrfTokenBytes = 32
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,50}$`)
