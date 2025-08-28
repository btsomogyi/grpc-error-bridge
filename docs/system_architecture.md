# System Architecture - gRPC Error Bridge Demonstration

## Overview

This system demonstrates complete error object reconstruction across gRPC service boundaries in a microservices chain architecture.

## Architecture Pattern: Microservices Chain

```
Service A (Client) → Service B (External Server) → Service C (Internal Server)
                  ←                              ←
                     Error Propagation Chain
```

## Service Responsibilities

### Service A (Client)
- **Role**: Initiating client
- **Responsibilities**:
  - Makes gRPC calls to Service B endpoints
  - Receives and reconstructs error objects from Service B
  - Imports Service B's error submodule for sentinel error comparison
  - Demonstrates error handling and comparison

### Service B (External Server)
- **Role**: Middle-tier service with dual responsibility
- **Responsibilities**:
  - Exposes gRPC endpoints for Service A
  - Makes gRPC calls to Service C endpoints
  - Marshals errors received from Service C
  - Unmarshals and potentially wraps/transforms errors
  - Re-marshals errors for Service A
  - Exports error submodule with sentinel errors

### Service C (Internal Server)
- **Role**: Internal service and error generator
- **Responsibilities**:
  - Exposes gRPC endpoints for Service B
  - Generates various types of errors for demonstration
  - Marshals errors for transmission to Service B
  - Exports error submodule with sentinel errors

## Error Flow Architecture

### Error Propagation Chain
1. **Service C**: Generates native Go error → Marshals to protobuf
2. **Service B**: Receives protobuf error → Unmarshals to Go error → Processes/wraps → Marshals to protobuf
3. **Service A**: Receives protobuf error → Unmarshals to original Go error object

### Error Types Demonstrated
- `ValidationError`: Input validation failures
- `NotFoundError`: Resource not found scenarios
- `InternalError`: Internal processing failures
- `TimeoutError`: Operation timeout scenarios
- `AuthorizationError`: Permission/access failures

## Module Organization

### Project Structure
```
grpc-error-bridge/
├── service-a/           # Client microservice
│   ├── main.go
│   ├── client.go
│   ├── go.mod
│   ├── go.sum
│   └── proto/
├── service-b/           # External server microservice
│   ├── main.go
│   ├── server.go
│   ├── client.go        # Client to Service C
│   ├── errors/          # Error submodule (exported)
│   │   ├── sentinel_errors.go
│   │   ├── error_marshalling.go
│   │   └── error_types.go
│   ├── proto/
│   ├── go.mod
│   └── go.sum
├── service-c/           # Internal server microservice
│   ├── main.go
│   ├── server.go
│   ├── errors/          # Error submodule (exported)
│   │   ├── sentinel_errors.go
│   │   ├── error_marshalling.go
│   │   └── error_types.go
│   ├── proto/
│   ├── go.mod
│   └── go.sum
├── proto/               # Shared protobuf definitions
│   ├── service_b.proto
│   ├── service_c.proto
│   └── errors.proto     # Error serialization schema
└── shared/              # Common utilities
    └── error_utils.go
```

### Error Submodule Design

Each service (B and C) exports an `errors` submodule containing:

#### sentinel_errors.go
```go
// Defines named error constants for comparison
var (
    ErrValidation = errors.New("validation failed")
    ErrNotFound   = errors.New("resource not found")
    ErrInternal   = errors.New("internal error")
    ErrTimeout    = errors.New("operation timeout")
    ErrUnauthorized = errors.New("unauthorized access")
)
```

#### error_marshalling.go
```go
// Provides marshalling/unmarshalling functions
func MarshalError(err error) (*pb.ErrorDetail, error)
func UnmarshalError(detail *pb.ErrorDetail) error
```

#### error_types.go
```go
// Custom error types with additional context
type ValidationError struct {
    Field   string
    Message string
    Code    int
}
```

## gRPC Service Definitions

### Service B Endpoints
1. **ProcessRequest**: Main business logic that may call Service C
2. **HealthCheck**: Health monitoring that can return various errors

### Service C Endpoints
1. **InternalProcess**: Core processing that generates demonstration errors
2. **DataOperation**: Data manipulation that can fail with specific error types

## Error Marshalling Strategy

### Protobuf Error Schema
```protobuf
message ErrorDetail {
  string type = 1;           // Error type identifier
  string message = 2;        // Error message
  int32 code = 3;           // Error code
  map<string, string> metadata = 4; // Additional error context
  string stack_trace = 5;    // Optional stack trace
  google.protobuf.Timestamp occurred_at = 6; // When error occurred
}
```

### Marshalling Process
1. **Identify Error Type**: Determine the specific Go error type
2. **Extract Metadata**: Capture all relevant error context
3. **Serialize to Protobuf**: Convert to wire format
4. **Preserve Identity**: Maintain enough information for reconstruction

### Unmarshalling Process
1. **Receive Protobuf**: Parse error detail message
2. **Identify Type**: Match to original Go error type
3. **Reconstruct Object**: Create identical error object
4. **Preserve Context**: Maintain all original metadata

## Integration Points

### Service Dependencies
- Service A imports Service B's error submodule
- Service B imports Service C's error submodule
- All services use shared protobuf definitions
- Common error utilities in shared module

### Communication Flow
1. **A → B**: gRPC call with potential error response
2. **B → C**: gRPC call with potential error response
3. **C → B**: Error marshalled as protobuf
4. **B → A**: Error potentially transformed and re-marshalled

## Key Architectural Decisions

### ADR-001: Error Submodule Pattern
**Decision**: Each service exports an `errors` submodule with sentinel errors
**Rationale**: Enables type-safe error comparison across service boundaries
**Trade-offs**: Requires careful version management, but provides compile-time safety

### ADR-002: Protobuf Error Serialization
**Decision**: Use structured protobuf messages for error serialization
**Rationale**: Preserves error type information and enables reconstruction
**Trade-offs**: More complex than simple string messages, but enables full fidelity

### ADR-003: Hierarchical Error Handling
**Decision**: Errors can be wrapped/transformed at each service layer
**Rationale**: Allows services to add context while preserving original error
**Trade-offs**: Potential complexity in error unwrapping, but provides rich context

### ADR-004: Independent Service Modules
**Decision**: Each service is a separate Go module
**Rationale**: Enables independent deployment and version management
**Trade-offs**: More complex dependency management, but better isolation

## Non-Functional Requirements

### Performance Considerations
- Minimal overhead for error marshalling/unmarshalling
- Efficient protobuf serialization
- Lazy error reconstruction where possible

### Security Considerations
- Sanitized error messages in production
- No sensitive data in error serialization
- Secure inter-service communication

### Scalability Considerations
- Stateless error handling
- No shared error state between services
- Horizontal scaling friendly design

## Demonstration Scenarios

### Scenario 1: Validation Error Propagation
1. Service A calls Service B with invalid input
2. Service B calls Service C with the input
3. Service C generates ValidationError
4. Error propagates back: C → B → A with full fidelity

### Scenario 2: Not Found Error with Context
1. Service A requests non-existent resource via Service B
2. Service B forwards request to Service C
3. Service C generates NotFoundError with resource details
4. Service A receives identical error object for comparison

### Scenario 3: Internal Error Wrapping
1. Service C generates InternalError
2. Service B wraps error with additional context
3. Service A receives both original and wrapped error information
4. Error unwrapping demonstrates error chain preservation

This architecture ensures complete error object reconstruction while maintaining clean separation of concerns and demonstrating advanced gRPC error handling patterns.