package utils

import "fmt"

type ServiceError struct {
	Message string `json:"error"`
	Details string `json:"details,omitempty"`
}

func (e *ServiceError) Error() string {
	return fmt.Sprintf("%s: %s", e.Message, e.Details)
}

func NewServiceError(message, details string) *ServiceError {
	return &ServiceError{
		Message: message,
		Details: details,
	}
}
