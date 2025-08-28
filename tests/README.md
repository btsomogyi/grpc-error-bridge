# gRPC Error Bridge Test Suite

Comprehensive testing framework for the gRPC error bridge demonstration.

## Test Structure

```
tests/
├── unit/           # Unit tests for error marshalling/unmarshalling
├── integration/    # Service-to-service integration tests
├── e2e/           # End-to-end testing scenarios
├── benchmarks/    # Performance benchmarks
└── utils/         # Test utilities and helpers
```

## Test Categories

### 1. Unit Tests (`tests/unit/`)
- Error marshalling accuracy
- Error unmarshalling completeness
- Sentinel error comparison
- Type preservation validation

### 2. Integration Tests (`tests/integration/`)
- A→B service communication
- B→C service communication
- Complete A→B→C chain
- Error propagation across boundaries

### 3. End-to-End Tests (`tests/e2e/`)
- Complete workflow scenarios
- Various error type handling
- Concurrent request testing
- Error recovery scenarios

### 4. Performance Benchmarks (`tests/benchmarks/`)
- Error marshalling performance
- Service response times
- Memory usage patterns
- Concurrent load testing

## Running Tests

```bash
# Run all tests
go test ./tests/...

# Run specific test categories
go test ./tests/unit/...
go test ./tests/integration/...
go test ./tests/e2e/...

# Run benchmarks
go test -bench=. ./tests/benchmarks/...
```

## Test Requirements

Each test must validate:
1. Error object type preservation
2. Sentinel error comparison accuracy
3. Complete error information reconstruction
4. Proper gRPC boundary handling