package utils

import "errors"

var (
	ErrNotFound     = errors.New("data not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrServerError  = errors.New("internal server error")
)
