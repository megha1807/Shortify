package repository

import "errors"

var (
	ErrNotFound  = errors.New("not found")
	ErrCodeTaken = errors.New("code already in use")
)
