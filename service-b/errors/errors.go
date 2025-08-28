package errors

import (
	"errors"
	"fmt"
)

// Sentinel errors for Service B
var (
	// ErrProcessingFailed indicates that data processing has failed
	ErrProcessingFailed = errors.New("processing failed")
	
	// ErrInvalidData indicates that the provided data is invalid
	ErrInvalidData = errors.New("invalid data provided")
	
	// ErrValidationFailed indicates that input validation has failed
	ErrValidationFailed = errors.New("validation failed")
	
	// ErrInvalidInput indicates that the input format is invalid
	ErrInvalidInput = errors.New("invalid input format")
	
	// ErrServiceCommunication indicates communication failure with service C
	ErrServiceCommunication = errors.New("service c communication failed")
	
	// ErrTimeout indicates that the operation timed out
	ErrTimeout = errors.New("operation timeout")
)

// ErrorCode represents a unique error code for each sentinel error
type ErrorCode string

const (
	CodeProcessingFailed      ErrorCode = "SB001"
	CodeInvalidData          ErrorCode = "SB002"
	CodeValidationFailed     ErrorCode = "SB003"
	CodeInvalidInput         ErrorCode = "SB004"
	CodeServiceCommunication ErrorCode = "SB005"
	CodeTimeout              ErrorCode = "SB006"
)

// ServiceBError represents a structured error from Service B
type ServiceBError struct {
	Code     ErrorCode         `json:"code"`
	Message  string           `json:"message"`
	Metadata map[string]string `json:"metadata,omitempty"`
	Cause    error            `json:"-"`
}

func (e *ServiceBError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *ServiceBError) Unwrap() error {
	return e.Cause
}

// NewServiceBError creates a new ServiceBError with the given code and message
func NewServiceBError(code ErrorCode, message string, cause error) *ServiceBError {
	return &ServiceBError{
		Code:     code,
		Message:  message,
		Cause:    cause,
		Metadata: make(map[string]string),
	}
}

// WithMetadata adds metadata to the error
func (e *ServiceBError) WithMetadata(key, value string) *ServiceBError {
	if e.Metadata == nil {
		e.Metadata = make(map[string]string)
	}
	e.Metadata[key] = value
	return e
}

// GetErrorCode returns the error code for a given sentinel error
func GetErrorCode(err error) ErrorCode {
	switch err {
	case ErrProcessingFailed:
		return CodeProcessingFailed
	case ErrInvalidData:
		return CodeInvalidData
	case ErrValidationFailed:
		return CodeValidationFailed
	case ErrInvalidInput:
		return CodeInvalidInput
	case ErrServiceCommunication:
		return CodeServiceCommunication
	case ErrTimeout:
		return CodeTimeout
	default:
		return ""
	}
}

// FromErrorCode returns the sentinel error for a given error code
func FromErrorCode(code ErrorCode) error {
	switch code {
	case CodeProcessingFailed:
		return ErrProcessingFailed
	case CodeInvalidData:
		return ErrInvalidData
	case CodeValidationFailed:
		return ErrValidationFailed
	case CodeInvalidInput:
		return ErrInvalidInput
	case CodeServiceCommunication:
		return ErrServiceCommunication
	case CodeTimeout:
		return ErrTimeout
	default:
		return nil
	}
}