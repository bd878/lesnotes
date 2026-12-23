package controller

import "errors"

var (
	ErrMessageIsRoot   = errors.New("message is root")
	ErrInvalidTreePage = errors.New("invalid tree pagination")
	ErrTreeTooDeep     = errors.New("tree exceeds maximum depth")
	ErrPrivateThread   = errors.New("private thread")
)
