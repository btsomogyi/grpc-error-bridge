# gRPC Error Bridge Demonstration

This repository demonstrates passing Golang error objects across gRPC service boundaries with complete reconstruction of the original error object on the client side.

## Architecture

The demonstration consists of three microservices:

- **Service A** (Client) - Calls Service B and demonstrates error reconstruction
- **Service B** (External Server) - Processes requests and calls Service C  
- **Service C** (Internal Server) - Executes tasks and checks resources

### Call Chain
```
Service A (client) → Service B (external server) → Service C (internal server)
```

## Key Features

1. **Complete Error Reconstruction**: Errors are marshalled to protobuf and unmarshalled back to their original Go error types
2. **Sentinel Error Support**: Services B and C export error submodules with sentinel errors for comparison
3. **Error Propagation**: Errors from Service C are properly propagated through Service B to Service A
4. **Metadata Preservation**: Error metadata and context information is preserved across service boundaries

## Project Structure

```
src/
├── proto/                    # Protobuf definitions and generated code
│   ├── common.proto         # Common error structures
│   ├── service_b.proto      # Service B API definition
│   ├── service_c.proto      # Service C API definition
│   └── error_marshal.go     # Error marshalling utilities
├── service-a/               # Service A (Client)
│   ├── client/              # gRPC client implementation
│   ├── main.go             # Service A executable
│   └── go.mod              # Go module definition
├── service-b/               # Service B (External Server)
│   ├── server/              # gRPC server implementation
│   ├── errors/              # Service B error submodule
│   ├── main.go             # Service B executable
│   └── go.mod              # Go module definition
└── service-c/               # Service C (Internal Server)
    ├── server/              # gRPC server implementation
    ├── errors/              # Service C error submodule
    ├── main.go             # Service C executable
    └── go.mod              # Go module definition
tests/                       # Integration tests
```

## Error Types

### Service B Errors
- `ErrProcessingFailed` - Data processing failure
- `ErrInvalidData` - Invalid input data
- `ErrValidationFailed` - Input validation failure
- `ErrInvalidInput` - Invalid input format
- `ErrServiceCommunication` - Service C communication error
- `ErrTimeout` - Operation timeout

### Service C Errors
- `ErrExecutionFailed` - Task execution failure
- `ErrTaskNotFound` - Task not found
- `ErrResourceUnavailable` - Resource unavailable
- `ErrResourceNotFound` - Resource not found
- `ErrInsufficientResources` - Insufficient resources
- `ErrInternalError` - Internal service error

## Running the Demonstration

### Prerequisites
- Go 1.21 or later
- Protocol Buffers compiler (`protoc`)
- Go protobuf plugins

```bash
# Install protobuf plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### Generate Protobuf Code
```bash
cd src/proto
protoc --go_out=. --go-grpc_out=. --proto_path=. *.proto
```

### Start the Services

1. **Start Service C** (Terminal 1):
```bash
cd src/service-c
go mod tidy
go run main.go
```

2. **Start Service B** (Terminal 2):
```bash
cd src/service-b
go mod tidy
go run main.go
```

3. **Run Service A Demo** (Terminal 3):
```bash
cd src/service-a
go mod tidy
go run main.go
```

### Expected Output

Service A will run through various scenarios demonstrating:

1. **Normal Processing** - Successful operations
2. **Error Generation** - Various error conditions
3. **Error Reconstruction** - How errors are unmarshalled and compared
4. **Sentinel Error Comparison** - Using `errors.Is()` with reconstructed errors

## Key Implementation Details

### Error Marshalling
Errors are converted to protobuf `ErrorDetail` messages containing:
- Error type information
- Error message
- Error code for sentinel comparison
- Metadata map for additional context
- Stack trace information (optional)

### Error Reconstruction
The client-side unmarshalling process:
1. Examines the error type and code
2. Looks up the corresponding sentinel error
3. Recreates the structured error with original metadata
4. Enables `errors.Is()` comparison with sentinel errors

### Protobuf Integration
Each service response uses a `oneof` field that can contain either:
- Success data specific to the operation
- `ErrorDetail` message with complete error information

## Testing

Run integration tests:
```bash
cd tests
go test -v ./...
```

The tests verify:
- Error marshalling/unmarshalling correctness
- Sentinel error comparison functionality
- Error propagation through the service chain
- Metadata preservation

## Demonstration Scenarios

The demo automatically runs through these scenarios:

1. **Normal Processing** - Shows successful operation
2. **Service B Errors** - `invalid_data`, `processing_failed`
3. **Service C Error Propagation** - Errors from Service C propagated through Service B
4. **Validation Errors** - `invalid_format`, `validation_failed`
5. **Resource Errors** - Service C resource checks with various error conditions

Each scenario demonstrates how the original error type, code, and metadata are preserved across service boundaries and can be properly compared using Go's standard `errors.Is()` function.