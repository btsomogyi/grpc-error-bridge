package integration

import (
	"context"
	"testing"
	"time"

	testutils "github.com/example/grpc-error-bridge/tests/utils"
)

func TestServiceChainErrorPropagation(t *testing.T) {
	suite := &testutils.ServiceTestSuite{
		ServiceA_Port: 50051,
		ServiceB_Port: 50052, 
		ServiceC_Port: 50053,
	}
	
	suite.SetupTestServices(t)
	defer suite.TeardownTestServices(t)
	
	testCases := []struct {
		name           string
		triggerService string  // Which service to trigger the error from
		errorType      string  // Type of error to trigger
		expectedChain  []string // Expected services in the call chain
	}{
		{
			name:           "ErrorFromServiceC",
			triggerService: "C",
			errorType:      "NotFound",
			expectedChain:  []string{"A", "B", "C"},
		},
		{
			name:           "ErrorFromServiceB", 
			triggerService: "B",
			errorType:      "Unauthorized",
			expectedChain:  []string{"A", "B"},
		},
		{
			name:           "ErrorFromServiceC_RateLimit",
			triggerService: "C",
			errorType:      "RateLimit", 
			expectedChain:  []string{"A", "B", "C"},
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := testutils.CreateTestContext(5 * time.Second)
			defer cancel()
			
			t.Logf("Testing error propagation: %s -> %s through chain %v", 
				tc.triggerService, tc.errorType, tc.expectedChain)
			
			// TODO: Make request to service A that will propagate through the chain
			// err := suite.ClientA.MakeRequest(ctx, tc.triggerService, tc.errorType)
			
			// TODO: Validate that the error propagated correctly through all services
			// validateErrorPropagation(t, err, tc.expectedChain, tc.errorType)
		})
	}
}

func TestCrossServiceBoundaryErrorReconstruction(t *testing.T) {
	suite := &testutils.ServiceTestSuite{
		ServiceA_Port: 50051,
		ServiceB_Port: 50052,
		ServiceC_Port: 50053,
	}
	
	suite.SetupTestServices(t)
	defer suite.TeardownTestServices(t)
	
	// Test individual service boundary crossings
	boundaryTests := []struct {
		name         string
		fromService  string
		toService    string
		errorType    string
	}{
		{"A_to_B_NotFound", "A", "B", "NotFound"},
		{"B_to_C_Unauthorized", "B", "C", "Unauthorized"},
		{"A_to_B_CustomError", "A", "B", "CustomError"},
		{"B_to_C_ComplexError", "B", "C", "ComplexError"},
	}
	
	for _, bt := range boundaryTests {
		t.Run(bt.name, func(t *testing.T) {
			ctx, cancel := testutils.CreateTestContext(5 * time.Second)
			defer cancel()
			
			t.Logf("Testing boundary crossing: %s -> %s with %s", 
				bt.fromService, bt.toService, bt.errorType)
			
			// TODO: Trigger error in target service and validate reconstruction
			// originalError := triggerErrorInService(bt.toService, bt.errorType)
			// receivedError := makeRequestToService(ctx, bt.fromService, bt.toService, bt.errorType)
			
			// testutils.AssertErrorEquality(t, originalError, receivedError, bt.name)
		})
	}
}

func TestConcurrentErrorPropagation(t *testing.T) {
	suite := &testutils.ServiceTestSuite{
		ServiceA_Port: 50051,
		ServiceB_Port: 50052,
		ServiceC_Port: 50053,
	}
	
	suite.SetupTestServices(t)
	defer suite.TeardownTestServices(t)
	
	// Test concurrent requests with different error types
	concurrentTests := []struct {
		name      string
		requests  int
		errorType string
	}{
		{"Concurrent_NotFound", 10, "NotFound"},
		{"Concurrent_Unauthorized", 5, "Unauthorized"},
		{"Concurrent_Mixed", 20, "Mixed"}, // Mix of different error types
	}
	
	for _, ct := range concurrentTests {
		t.Run(ct.name, func(t *testing.T) {
			ctx, cancel := testutils.CreateTestContext(10 * time.Second)
			defer cancel()
			
			t.Logf("Testing %d concurrent requests with %s errors", ct.requests, ct.errorType)
			
			// TODO: Make concurrent requests and validate all errors are properly reconstructed
			results := make(chan error, ct.requests)
			
			for i := 0; i < ct.requests; i++ {
				go func(requestID int) {
					// TODO: Make request through service chain
					// err := suite.ClientA.MakeRequest(ctx, "C", ct.errorType)
					// results <- err
					results <- nil // Placeholder
				}(i)
			}
			
			// Collect and validate all results
			for i := 0; i < ct.requests; i++ {
				select {
				case err := <-results:
					// TODO: Validate error reconstruction
					if ct.errorType != "Mixed" && err != nil {
						t.Logf("Request %d received error: %v (type: %T)", i, err, err)
					}
				case <-ctx.Done():
					t.Fatalf("Timeout waiting for concurrent request %d", i)
				}
			}
		})
	}
}

func TestErrorContextPreservation(t *testing.T) {
	suite := &testutils.ServiceTestSuite{
		ServiceA_Port: 50051,
		ServiceB_Port: 50052,
		ServiceC_Port: 50053,
	}
	
	suite.SetupTestServices(t)
	defer suite.TeardownTestServices(t)
	
	// Test that error context (stack traces, metadata, etc.) is preserved
	contextTests := []struct {
		name        string
		errorType   string
		contextKeys []string // Keys that should be preserved in error context
	}{
		{
			name:        "StackTrace", 
			errorType:   "WithStackTrace",
			contextKeys: []string{"stack_trace", "source_file", "line_number"},
		},
		{
			name:        "Metadata",
			errorType:   "WithMetadata", 
			contextKeys: []string{"request_id", "user_id", "timestamp"},
		},
		{
			name:        "FullContext",
			errorType:   "WithFullContext",
			contextKeys: []string{"stack_trace", "metadata", "source_service", "request_path"},
		},
	}
	
	for _, ct := range contextTests {
		t.Run(ct.name, func(t *testing.T) {
			ctx, cancel := testutils.CreateTestContext(5 * time.Second)
			defer cancel()
			
			t.Logf("Testing error context preservation for: %s", ct.name)
			
			// TODO: Make request that generates error with context
			// err := suite.ClientA.MakeRequest(ctx, "C", ct.errorType)
			
			// TODO: Validate that all context keys are preserved
			// validateErrorContext(t, err, ct.contextKeys)
		})
	}
}

// Helper functions (to be implemented when services are available)

func validateErrorPropagation(t *testing.T, err error, expectedChain []string, errorType string) {
	t.Helper()
	
	if err == nil {
		t.Fatal("Expected error but got nil")
	}
	
	t.Logf("Validating error propagation through chain: %v", expectedChain)
	
	// TODO: Validate that error contains information about the call chain
	// TODO: Validate that the original error type is preserved
	// TODO: Validate that each service in the chain is represented
}

func validateErrorContext(t *testing.T, err error, expectedKeys []string) {
	t.Helper()
	
	if err == nil {
		t.Fatal("Expected error with context but got nil")
	}
	
	t.Logf("Validating error context keys: %v", expectedKeys)
	
	// TODO: Extract error context/metadata
	// TODO: Validate that all expected keys are present
	// TODO: Validate that context values are meaningful
}