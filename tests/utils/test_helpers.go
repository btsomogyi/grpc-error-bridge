package testutils

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrorTestCase represents a test case for error handling
type ErrorTestCase struct {
	Name           string
	InputError     error
	ExpectedType   string
	ExpectedCode   codes.Code
	ExpectedMsg    string
	SentinelCheck  func(error) bool
	CustomValidator func(t *testing.T, original, reconstructed error)
}

// ServiceTestSuite provides common test functionality for gRPC services
type ServiceTestSuite struct {
	ServiceA_Port int
	ServiceB_Port int
	ServiceC_Port int
	ClientA       interface{}
	ClientB       interface{}
	ClientC       interface{}
}

// SetupTestServices initializes all three microservices for testing
func (s *ServiceTestSuite) SetupTestServices(t *testing.T) {
	// This will be implemented once services are available
	t.Log("Setting up test services A, B, and C")
	
	// TODO: Start services on test ports
	// TODO: Create gRPC clients
	// TODO: Wait for services to be ready
}

// TeardownTestServices cleanly shuts down all test services
func (s *ServiceTestSuite) TeardownTestServices(t *testing.T) {
	t.Log("Tearing down test services")
	
	// TODO: Close gRPC connections
	// TODO: Stop services
	// TODO: Cleanup resources
}

// AssertErrorEquality verifies that two errors are functionally equivalent
func AssertErrorEquality(t *testing.T, original, reconstructed error, testName string) {
	t.Helper()
	
	if original == nil && reconstructed == nil {
		return
	}
	
	if original == nil || reconstructed == nil {
		t.Fatalf("%s: Nil mismatch - original: %v, reconstructed: %v", testName, original, reconstructed)
	}
	
	// Check error messages
	if original.Error() != reconstructed.Error() {
		t.Errorf("%s: Error messages don't match - original: %s, reconstructed: %s", 
			testName, original.Error(), reconstructed.Error())
	}
	
	// Check error types
	originalType := reflect.TypeOf(original)
	reconstructedType := reflect.TypeOf(reconstructed)
	
	if originalType != reconstructedType {
		t.Errorf("%s: Error types don't match - original: %s, reconstructed: %s", 
			testName, originalType, reconstructedType)
	}
}

// AssertSentinelErrorComparison verifies that sentinel error comparison works correctly
func AssertSentinelErrorComparison(t *testing.T, sentinelError, reconstructedError error, shouldMatch bool, testName string) {
	t.Helper()
	
	// Test direct equality
	isEqual := sentinelError == reconstructedError
	
	// Test error.Is comparison
	isMatch := false
	if reconstructedError != nil {
		// This will need to use errors.Is once error wrapping is implemented
		isMatch = reconstructedError.Error() == sentinelError.Error()
	}
	
	if shouldMatch {
		if !isMatch {
			t.Errorf("%s: Sentinel error should match reconstructed error - sentinel: %v, reconstructed: %v", 
				testName, sentinelError, reconstructedError)
		}
	} else {
		if isMatch {
			t.Errorf("%s: Sentinel error should not match reconstructed error - sentinel: %v, reconstructed: %v", 
				testName, sentinelError, reconstructedError)
		}
	}
}

// CreateTestContext creates a context with timeout for testing
func CreateTestContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

// WaitForService waits for a gRPC service to be ready
func WaitForService(address string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	
	conn, err := grpc.DialContext(ctx, address, grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		return fmt.Errorf("failed to connect to service at %s: %w", address, err)
	}
	defer conn.Close()
	
	return nil
}

// GenerateErrorTestCases creates common error test scenarios
func GenerateErrorTestCases() []ErrorTestCase {
	return []ErrorTestCase{
		{
			Name:         "Standard Error",
			InputError:   fmt.Errorf("standard error message"),
			ExpectedType: "*errors.errorString",
			ExpectedCode: codes.Unknown,
			ExpectedMsg:  "standard error message",
		},
		{
			Name:         "Custom Error Type",
			InputError:   &CustomTestError{Message: "custom error", Code: "TEST001"},
			ExpectedType: "*testutils.CustomTestError", 
			ExpectedCode: codes.Internal,
			ExpectedMsg:  "custom error",
		},
		{
			Name:         "Wrapped Error",
			InputError:   fmt.Errorf("wrapped: %w", fmt.Errorf("inner error")),
			ExpectedType: "*fmt.wrapError",
			ExpectedCode: codes.Unknown,
			ExpectedMsg:  "wrapped: inner error",
		},
	}
}

// CustomTestError is a custom error type for testing
type CustomTestError struct {
	Message string
	Code    string
}

func (e *CustomTestError) Error() string {
	return e.Message
}

// GRPCStatusFromError converts an error to gRPC status for testing
func GRPCStatusFromError(err error) *status.Status {
	if err == nil {
		return status.New(codes.OK, "")
	}
	
	// This will be enhanced once error marshalling is implemented
	return status.New(codes.Unknown, err.Error())
}

// ValidateErrorMarshallingRoundTrip tests complete marshalling/unmarshalling cycle
func ValidateErrorMarshallingRoundTrip(t *testing.T, originalError error) {
	t.Helper()
	
	// This will be implemented once marshalling functions are available
	t.Logf("Testing marshalling round trip for error: %v (type: %T)", originalError, originalError)
	
	// TODO: Marshal error to gRPC format
	// TODO: Unmarshal back to Go error
	// TODO: Validate equality using AssertErrorEquality
}