package errors

import (
	"errors"
	"fmt"
)

// Sentinel errors for Service C
var (
	// ErrExecutionFailed indicates that task execution has failed
	ErrExecutionFailed = errors.New("execution failed")
	
	// ErrTaskNotFound indicates that the requested task was not found
	ErrTaskNotFound = errors.New("task not found")
	
	// ErrResourceUnavailable indicates that the required resource is unavailable
	ErrResourceUnavailable = errors.New("resource unavailable")
	
	// ErrResourceNotFound indicates that the requested resource was not found
	ErrResourceNotFound = errors.New("resource not found")
	
	// ErrInsufficientResources indicates insufficient resources for the operation
	ErrInsufficientResources = errors.New("insufficient resources")
	
	// ErrInternalError indicates an internal service error
	ErrInternalError = errors.New("internal service error")
)

// ErrorCode represents a unique error code for each sentinel error
type ErrorCode string

const (
	CodeExecutionFailed        ErrorCode = "SC001"
	CodeTaskNotFound          ErrorCode = "SC002"
	CodeResourceUnavailable   ErrorCode = "SC003"
	CodeResourceNotFound      ErrorCode = "SC004"
	CodeInsufficientResources ErrorCode = "SC005"
	CodeInternalError         ErrorCode = "SC006"
)

// ServiceCError represents a structured error from Service C
type ServiceCError struct {
	Code     ErrorCode         `json:"code"`
	Message  string           `json:"message"`
	Metadata map[string]string `json:"metadata,omitempty"`
	Cause    error            `json:"-"`
}

func (e *ServiceCError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *ServiceCError) Unwrap() error {
	return e.Cause
}

// NewServiceCError creates a new ServiceCError with the given code and message
func NewServiceCError(code ErrorCode, message string, cause error) *ServiceCError {
	return &ServiceCError{
		Code:     code,
		Message:  message,
		Cause:    cause,
		Metadata: make(map[string]string),
	}
}

// WithMetadata adds metadata to the error
func (e *ServiceCError) WithMetadata(key, value string) *ServiceCError {
	if e.Metadata == nil {
		e.Metadata = make(map[string]string)
	}
	e.Metadata[key] = value
	return e
}

// GetErrorCode returns the error code for a given sentinel error
func GetErrorCode(err error) ErrorCode {
	switch err {
	case ErrExecutionFailed:
		return CodeExecutionFailed
	case ErrTaskNotFound:
		return CodeTaskNotFound
	case ErrResourceUnavailable:
		return CodeResourceUnavailable
	case ErrResourceNotFound:
		return CodeResourceNotFound
	case ErrInsufficientResources:
		return CodeInsufficientResources
	case ErrInternalError:
		return CodeInternalError
	default:
		return ""
	}
}

// FromErrorCode returns the sentinel error for a given error code
func FromErrorCode(code ErrorCode) error {
	switch code {
	case CodeExecutionFailed:
		return ErrExecutionFailed
	case CodeTaskNotFound:
		return ErrTaskNotFound
	case CodeResourceUnavailable:
		return ErrResourceUnavailable
	case CodeResourceNotFound:
		return CodeResourceNotFound
	case CodeInsufficientResources:
		return ErrInsufficientResources
	case CodeInternalError:
		return ErrInternalError
	default:
		return nil
	}
}