# Implementation Guide - gRPC Error Bridge

## Overview

This guide provides detailed implementation instructions for the gRPC Error Bridge demonstration system, focusing on complete error object reconstruction across service boundaries.

## Implementation Phases

### Phase 1: Project Structure Setup

```bash
# Create the main project structure
mkdir -p service-a/{proto,cmd}
mkdir -p service-b/{errors,proto,cmd}
mkdir -p service-c/{errors,proto,cmd}
mkdir -p proto
mkdir -p shared

# Initialize Go modules for each service
cd service-a && go mod init github.com/bastion/grpc-error-bridge/service-a
cd service-b && go mod init github.com/bastion/grpc-error-bridge/service-b
cd service-c && go mod init github.com/bastion/grpc-error-bridge/service-c
```

### Phase 2: Protobuf Code Generation

```bash
# Install protoc-gen-go and protoc-gen-go-grpc
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate Go code from protobuf definitions
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/*.proto
```

## Error Submodule Implementation

### Service B Error Submodule Structure

```go
// service-b/errors/sentinel_errors.go
package errors

import "errors"

// Sentinel errors for Service B
var (
    ErrProcessingFailed = errors.New("processing failed")
    ErrServiceUnavailable = errors.New("service unavailable")
    ErrValidationFailed = errors.New("validation failed")
    ErrTimeout = errors.New("operation timeout")
)

// Error codes for programmatic handling
const (
    CodeProcessingFailed = 2001
    CodeServiceUnavailable = 2002
    CodeValidationFailed = 2003
    CodeTimeout = 2004
)
```

```go
// service-b/errors/error_types.go
package errors

import (
    "fmt"
    "time"
)

// ProcessingError represents a processing failure with context
type ProcessingError struct {
    Operation string
    Cause     error
    Timestamp time.Time
    Metadata  map[string]string
}

func (e *ProcessingError) Error() string {
    return fmt.Sprintf("processing failed for operation %s: %v", e.Operation, e.Cause)
}

func (e *ProcessingError) Unwrap() error {
    return e.Cause
}

// ValidationError represents input validation failures
type ValidationError struct {
    Field   string
    Value   interface{}
    Rule    string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed for field %s: %s", e.Field, e.Message)
}
```

```go
// service-b/errors/error_marshalling.go
package errors

import (
    "encoding/json"
    "fmt"
    "time"
    
    pb "github.com/bastion/grpc-error-bridge/proto"
    "google.golang.org/protobuf/types/known/timestamppb"
)

// MarshalError converts a Go error to protobuf ErrorDetail
func MarshalError(err error, sourceService string) (*pb.ErrorDetail, error) {
    if err == nil {
        return nil, nil
    }
    
    detail := &pb.ErrorDetail{
        Message:       err.Error(),
        OccurredAt:    timestamppb.New(time.Now()),
        SourceService: sourceService,
        Metadata:      make(map[string]string),
    }
    
    // Handle specific error types
    switch e := err.(type) {
    case *ProcessingError:
        detail.Type = "ProcessingError"
        detail.Code = CodeProcessingFailed
        detail.Metadata["operation"] = e.Operation
        detail.Metadata["timestamp"] = e.Timestamp.Format(time.RFC3339)
        
        // Marshal additional metadata
        for k, v := range e.Metadata {
            detail.Metadata[k] = v
        }
        
        // Handle wrapped error
        if e.Cause != nil {
            wrappedDetail, err := MarshalError(e.Cause, sourceService)
            if err != nil {
                return nil, fmt.Errorf("failed to marshal wrapped error: %w", err)
            }
            detail.WrappedError = wrappedDetail
        }
        
    case *ValidationError:
        detail.Type = "ValidationError"
        detail.Code = CodeValidationFailed
        detail.Metadata["field"] = e.Field
        detail.Metadata["rule"] = e.Rule
        
        // Serialize value to JSON for complex types
        if e.Value != nil {
            if valueBytes, err := json.Marshal(e.Value); err == nil {
                detail.Metadata["value"] = string(valueBytes)
            }
        }
        
    default:
        // Handle sentinel errors
        detail.Type = "GenericError"
        detail.Code = 0
        
        switch err {
        case ErrProcessingFailed:
            detail.Type = "ProcessingFailed"
            detail.Code = CodeProcessingFailed
        case ErrServiceUnavailable:
            detail.Type = "ServiceUnavailable"
            detail.Code = CodeServiceUnavailable
        case ErrValidationFailed:
            detail.Type = "ValidationFailed"
            detail.Code = CodeValidationFailed
        case ErrTimeout:
            detail.Type = "Timeout"
            detail.Code = CodeTimeout
        }
    }
    
    return detail, nil
}

// UnmarshalError reconstructs a Go error from protobuf ErrorDetail
func UnmarshalError(detail *pb.ErrorDetail) error {
    if detail == nil {
        return nil
    }
    
    switch detail.Type {
    case "ProcessingError":
        procErr := &ProcessingError{
            Operation: detail.Metadata["operation"],
            Timestamp: time.Now(),
            Metadata:  make(map[string]string),
        }
        
        // Parse timestamp if present
        if ts, exists := detail.Metadata["timestamp"]; exists {
            if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
                procErr.Timestamp = parsed
            }
        }
        
        // Copy metadata
        for k, v := range detail.Metadata {
            if k != "operation" && k != "timestamp" {
                procErr.Metadata[k] = v
            }
        }
        
        // Reconstruct wrapped error
        if detail.WrappedError != nil {
            procErr.Cause = UnmarshalError(detail.WrappedError)
        }
        
        return procErr
        
    case "ValidationError":
        valErr := &ValidationError{
            Field:   detail.Metadata["field"],
            Rule:    detail.Metadata["rule"],
            Message: detail.Message,
        }
        
        // Deserialize value if present
        if valueStr, exists := detail.Metadata["value"]; exists {
            var value interface{}
            if err := json.Unmarshal([]byte(valueStr), &value); err == nil {
                valErr.Value = value
            }
        }
        
        return valErr
        
    // Handle sentinel errors
    case "ProcessingFailed":
        return ErrProcessingFailed
    case "ServiceUnavailable":
        return ErrServiceUnavailable
    case "ValidationFailed":
        return ErrValidationFailed
    case "Timeout":
        return ErrTimeout
        
    default:
        // Generic error reconstruction
        return fmt.Errorf(detail.Message)
    }
}
```

### Service C Error Submodule

Service C follows the same pattern with its own sentinel errors and custom types:

```go
// service-c/errors/sentinel_errors.go
package errors

import "errors"

// Sentinel errors for Service C
var (
    ErrResourceNotFound = errors.New("resource not found")
    ErrInternalFailure = errors.New("internal failure")
    ErrDataCorruption = errors.New("data corruption")
    ErrUnauthorized = errors.New("unauthorized access")
)

// Error codes for programmatic handling
const (
    CodeResourceNotFound = 3001
    CodeInternalFailure = 3002
    CodeDataCorruption = 3003
    CodeUnauthorized = 3004
)
```

## Service Implementation Patterns

### Service B Implementation

```go
// service-b/server.go
package main

import (
    "context"
    "fmt"
    "log"
    "net"
    
    berrors "github.com/bastion/grpc-error-bridge/service-b/errors"
    pb "github.com/bastion/grpc-error-bridge/proto"
    "google.golang.org/grpc"
)

type ServiceBServer struct {
    pb.UnimplementedServiceBServer
    serviceCClient pb.ServiceCClient
}

func (s *ServiceBServer) ProcessRequest(ctx context.Context, req *pb.ProcessRequestB) (*pb.ProcessResponseB, error) {
    // Validation logic that might trigger ValidationError
    if req.TriggerValidationError {
        valErr := &berrors.ValidationError{
            Field:   "data",
            Value:   req.Data,
            Rule:    "non-empty",
            Message: "data field cannot be empty",
        }
        
        errorDetail, err := berrors.MarshalError(valErr, "service-b")
        if err != nil {
            return nil, fmt.Errorf("failed to marshal error: %w", err)
        }
        
        return &pb.ProcessResponseB{
            Result: &pb.ProcessResponseB_Error{
                Error: &pb.ErrorResponse{
                    Error:         errorDetail,
                    RequestId:     req.RequestId,
                    CorrelationId: generateCorrelationID(),
                },
            },
        }, nil
    }
    
    // Call Service C if requested
    if req.ShouldCallServiceC {
        cReq := &pb.InternalProcessRequest{
            RequestId:              req.RequestId,
            OperationType:          "process_data",
            DataPayload:            req.Data,
            TriggerValidationError: req.TriggerValidationError,
            TriggerInternalError:   false,
        }
        
        cResp, err := s.serviceCClient.InternalProcess(ctx, cReq)
        if err != nil {
            // Handle gRPC error
            procErr := &berrors.ProcessingError{
                Operation: "call_service_c",
                Cause:     err,
                Timestamp: time.Now(),
                Metadata:  map[string]string{"service": "service-c"},
            }
            
            errorDetail, marshalErr := berrors.MarshalError(procErr, "service-b")
            if marshalErr != nil {
                return nil, fmt.Errorf("failed to marshal processing error: %w", marshalErr)
            }
            
            return &pb.ProcessResponseB{
                Result: &pb.ProcessResponseB_Error{
                    Error: &pb.ErrorResponse{
                        Error:         errorDetail,
                        RequestId:     req.RequestId,
                        CorrelationId: generateCorrelationID(),
                    },
                },
            }, nil
        }
        
        // Check if Service C returned an error
        if errorResp := cResp.GetError(); errorResp != nil {
            // Unmarshal the error from Service C
            originalErr := berrors.UnmarshalError(errorResp.Error)
            
            // Optionally wrap it with additional context
            wrappedErr := &berrors.ProcessingError{
                Operation: "process_via_service_c",
                Cause:     originalErr,
                Timestamp: time.Now(),
                Metadata: map[string]string{
                    "source_service":    "service-c",
                    "original_request":  req.RequestId,
                    "downstream_error":  errorResp.Error.Type,
                },
            }
            
            // Re-marshal for Service A
            errorDetail, marshalErr := berrors.MarshalError(wrappedErr, "service-b")
            if marshalErr != nil {
                return nil, fmt.Errorf("failed to marshal wrapped error: %w", marshalErr)
            }
            
            return &pb.ProcessResponseB{
                Result: &pb.ProcessResponseB_Error{
                    Error: &pb.ErrorResponse{
                        Error:         errorDetail,
                        RequestId:     req.RequestId,
                        CorrelationId: generateCorrelationID(),
                    },
                },
            }, nil
        }
        
        // Process successful response from Service C
        successData := cResp.GetSuccess()
        return &pb.ProcessResponseB{
            Result: &pb.ProcessResponseB_Success{
                Success: &pb.ProcessSuccessB{
                    ResultData:  fmt.Sprintf("Processed via Service C: %s", successData.ProcessedData),
                    ProcessedBy: "service-b",
                    ProcessedAt: timestamppb.Now(),
                },
            },
        }, nil
    }
    
    // Direct processing without calling Service C
    return &pb.ProcessResponseB{
        Result: &pb.ProcessResponseB_Success{
            Success: &pb.ProcessSuccessB{
                ResultData:  fmt.Sprintf("Processed directly: %s", req.Data),
                ProcessedBy: "service-b",
                ProcessedAt: timestamppb.Now(),
            },
        },
    }, nil
}

func generateCorrelationID() string {
    return fmt.Sprintf("corr-%d", time.Now().UnixNano())
}
```

## Error Demonstration Scenarios

### Scenario 1: Direct Error Generation
```go
func TestDirectErrorGeneration(t *testing.T) {
    // Service A calls Service B
    // Service B generates ValidationError
    // Service A receives and reconstructs identical error
}
```

### Scenario 2: Error Propagation Chain
```go
func TestErrorPropagationChain(t *testing.T) {
    // Service A → Service B → Service C
    // Service C generates NotFoundError
    // Error propagates back: C → B → A
    // Service A receives original error object
}
```

### Scenario 3: Error Wrapping
```go
func TestErrorWrapping(t *testing.T) {
    // Service C generates InternalError
    // Service B wraps it with ProcessingError
    // Service A receives wrapped error with full chain
    // Error unwrapping reveals original error
}
```

## Testing Strategy

### Unit Tests
- Test error marshalling/unmarshalling fidelity
- Verify sentinel error reconstruction
- Test error metadata preservation

### Integration Tests
- End-to-end error propagation
- Service interaction scenarios
- Error correlation tracking

### Demonstration Scripts
- Automated scenario execution
- Interactive error triggering
- Response validation

## Key Implementation Considerations

### Performance
- Efficient protobuf serialization
- Minimal marshalling overhead
- Lazy error reconstruction

### Security
- Sanitize sensitive error data
- Validate error reconstruction
- Prevent error injection attacks

### Maintainability
- Clear error type hierarchies
- Consistent naming conventions
- Comprehensive error documentation

This implementation guide provides the foundation for creating a robust gRPC error bridge demonstration that showcases complete error object reconstruction across service boundaries.