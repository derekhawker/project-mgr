package app

import (
	"errors"
)

var (
	errorsNewNameEmpty   = errors.New("name must not be empty")
	errorsNewNameControl = errors.New("control characters are not allowed")
)
