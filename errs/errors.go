package errs

import "errors"

var (
	ErrRequestTooLarge = errors.New("request body too large")
	ErrInvalidRequest  = errors.New("invalid request body")
	ErrInvalidInput    = errors.New("invalid input")
	ErrInvalidBanner   = errors.New("invalid banner style")
)
