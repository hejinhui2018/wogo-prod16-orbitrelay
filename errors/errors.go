package errors

import "fmt"

// CodeError is a structured business error.
type CodeError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Cause   error  `json:"-"`
}

func (e *CodeError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return e.Code + ": " + e.Message
}

// New creates a structured error.
func New(code, message string) *CodeError { return &CodeError{Code: code, Message: message} }
