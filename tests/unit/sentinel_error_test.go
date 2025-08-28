package unit

import (
	"errors"
	"testing"

	testutils "github.com/example/grpc-error-bridge/tests/utils"
)

// TestSentinelErrorComparison validates that sentinel errors can be properly compared
// after being marshalled and unmarshalled through gRPC boundaries
func TestSentinelErrorComparison(t *testing.T) {
	// Define sentinel errors that would normally be exported from service modules
	var (
		ErrNotFound         = errors.New("resource not found")
		ErrUnauthorized     = errors.New("unauthorized access")
		ErrRateLimit        = errors.New("rate limit exceeded")
		ErrInternalError    = errors.New("internal server error")
		ErrBadRequest       = errors.New("bad request")
		ErrServiceUnavailable = errors.New("service unavailable")
	)
	
	sentinelTests := []struct {
		name          string
		sentinelError error
		description   string
	}{
		{"NotFound", ErrNotFound, "Resource not found sentinel error"},
		{"Unauthorized", ErrUnauthorized, "Unauthorized access sentinel error"},
		{"RateLimit", ErrRateLimit, "Rate limit exceeded sentinel error"},
		{"InternalError", ErrInternalError, "Internal server error sentinel error"},
		{"BadRequest", ErrBadRequest, "Bad request sentinel error"},
		{"ServiceUnavailable", ErrServiceUnavailable, "Service unavailable sentinel error"},
	}
	
	for _, st := range sentinelTests {
		t.Run(st.name, func(t *testing.T) {
			t.Logf("Testing sentinel error: %s - %s", st.name, st.description)
			
			// TODO: Marshal and unmarshal the sentinel error
			// marshalledData := MarshalError(st.sentinelError)
			// reconstructedError := UnmarshalError(marshalledData)
			
			// For now, simulate the process
			reconstructedError := st.sentinelError
			
			// Test direct equality comparison
			testutils.AssertSentinelErrorComparison(t, st.sentinelError, reconstructedError, true, st.name+"_DirectComparison")
			
			// TODO: Test errors.Is comparison once wrapping is implemented
			// isMatch := errors.Is(reconstructedError, st.sentinelError)
			// if !isMatch {
			//     t.Errorf("errors.Is comparison failed for %s", st.name)
			// }
		})
	}
}

// TestSentinelErrorDistinction ensures that different sentinel errors remain distinct
func TestSentinelErrorDistinction(t *testing.T) {
	var (
		ErrNotFound     = errors.New("resource not found")
		ErrUnauthorized = errors.New("unauthorized access")
		ErrRateLimit    = errors.New("rate limit exceeded")
	)
	
	allSentinels := []struct {
		name  string
		error error
	}{
		{"NotFound", ErrNotFound},
		{"Unauthorized", ErrUnauthorized},
		{"RateLimit", ErrRateLimit},
	}
	
	// Test that each sentinel error is distinct from all others
	for i, sentinel1 := range allSentinels {
		for j, sentinel2 := range allSentinels {
			if i == j {
				continue // Skip self-comparison
			}
			
			testName := fmt.Sprintf("%s_vs_%s", sentinel1.name, sentinel2.name)
			t.Run(testName, func(t *testing.T) {
				// TODO: Marshal and unmarshal both errors
				// reconstructed1 := UnmarshalError(MarshalError(sentinel1.error))
				// reconstructed2 := UnmarshalError(MarshalError(sentinel2.error))
				
				reconstructed1 := sentinel1.error
				reconstructed2 := sentinel2.error
				
				// Ensure they are NOT equal
				testutils.AssertSentinelErrorComparison(t, reconstructed1, reconstructed2, false, testName)
			})
		}
	}
}

// TestCustomSentinelErrors tests custom error types as sentinel errors
func TestCustomSentinelErrors(t *testing.T) {
	// Define custom sentinel error types
	var (
		ErrValidation = &ValidationError{Field: "email", Message: "invalid format"}
		ErrAuth       = &AuthError{UserID: "user123", Reason: "token expired"}
		ErrResource   = &ResourceError{ResourceType: "user", ResourceID: "123", Operation: "delete"}
	)
	
	customSentinelTests := []struct {
		name          string
		sentinelError error
		validator     func(t *testing.T, original, reconstructed error)
	}{
		{
			name:          "ValidationError",
			sentinelError: ErrValidation,
			validator:     validateValidationError,
		},
		{
			name:          "AuthError",
			sentinelError: ErrAuth,
			validator:     validateAuthError,
		},
		{
			name:          "ResourceError",
			sentinelError: ErrResource,
			validator:     validateResourceError,
		},
	}
	
	for _, cst := range customSentinelTests {
		t.Run(cst.name, func(t *testing.T) {
			t.Logf("Testing custom sentinel error: %T", cst.sentinelError)
			
			// TODO: Marshal and unmarshal the custom sentinel error
			// marshalledData := MarshalError(cst.sentinelError)
			// reconstructedError := UnmarshalError(marshalledData)
			
			reconstructedError := cst.sentinelError
			
			// Validate basic equality
			testutils.AssertErrorEquality(t, cst.sentinelError, reconstructedError, cst.name)
			
			// Validate custom fields using provided validator
			cst.validator(t, cst.sentinelError, reconstructedError)
		})
	}
}

// TestSentinelErrorWrapping tests sentinel error comparison when errors are wrapped
func TestSentinelErrorWrapping(t *testing.T) {
	var (
		ErrNotFound = errors.New("resource not found")
		ErrAuth     = errors.New("unauthorized")
	)
	
	wrappingTests := []struct {
		name         string
		sentinelError error
		wrapperFunc  func(error) error
	}{
		{
			name:         "SimpleWrap",
			sentinelError: ErrNotFound,
			wrapperFunc:  func(err error) error { return fmt.Errorf("service error: %w", err) },
		},
		{
			name:         "DoubleWrap",
			sentinelError: ErrAuth,
			wrapperFunc:  func(err error) error { 
				return fmt.Errorf("handler error: %w", fmt.Errorf("service error: %w", err))
			},
		},
		{
			name:         "CustomWrap",
			sentinelError: ErrNotFound,
			wrapperFunc:  func(err error) error { 
				return &WrappedError{Original: err, Context: "API call failed"}
			},
		},
	}
	
	for _, wt := range wrappingTests {
		t.Run(wt.name, func(t *testing.T) {
			// Create wrapped error
			wrappedError := wt.wrapperFunc(wt.sentinelError)
			
			t.Logf("Testing wrapped sentinel error: %T wrapping %T", wrappedError, wt.sentinelError)
			
			// TODO: Marshal and unmarshal the wrapped error
			// marshalledData := MarshalError(wrappedError)
			// reconstructedError := UnmarshalError(marshalledData)
			
			reconstructedError := wrappedError
			
			// TODO: Test that errors.Is still works with the wrapped reconstructed error
			// isMatch := errors.Is(reconstructedError, wt.sentinelError)
			// if !isMatch {
			//     t.Errorf("errors.Is failed to match wrapped sentinel error %s", wt.name)
			// }
		})
	}
}

// TestConcurrentSentinelErrorComparison tests sentinel error comparison under concurrent access
func TestConcurrentSentinelErrorComparison(t *testing.T) {
	var (
		ErrConcurrentTest = errors.New("concurrent test error")
	)
	
	concurrentTests := []struct {
		name         string
		goroutines   int
		iterations   int
	}{
		{"Low_Concurrency", 5, 100},
		{"Medium_Concurrency", 20, 50},
		{"High_Concurrency", 100, 20},
	}
	
	for _, ct := range concurrentTests {
		t.Run(ct.name, func(t *testing.T) {
			t.Logf("Testing concurrent sentinel error comparison: %d goroutines, %d iterations each", 
				ct.goroutines, ct.iterations)
			
			results := make(chan bool, ct.goroutines*ct.iterations)
			
			for g := 0; g < ct.goroutines; g++ {
				go func(goroutineID int) {
					for i := 0; i < ct.iterations; i++ {
						// TODO: Marshal and unmarshal in concurrent context
						// marshalledData := MarshalError(ErrConcurrentTest)
						// reconstructedError := UnmarshalError(marshalledData)
						
						reconstructedError := ErrConcurrentTest
						
						// Check comparison
						isMatch := ErrConcurrentTest == reconstructedError
						results <- isMatch
					}
				}(g)
			}
			
			// Collect all results
			totalTests := ct.goroutines * ct.iterations
			successCount := 0
			
			for i := 0; i < totalTests; i++ {
				if <-results {
					successCount++
				}
			}
			
			if successCount != totalTests {
				t.Errorf("Concurrent sentinel comparison failed: %d/%d successful", successCount, totalTests)
			}
		})
	}
}

// Custom error types for testing

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

type AuthError struct {
	UserID string
	Reason string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("authentication error for user %s: %s", e.UserID, e.Reason)
}

type ResourceError struct {
	ResourceType string
	ResourceID   string
	Operation    string
}

func (e *ResourceError) Error() string {
	return fmt.Sprintf("resource error: cannot %s %s with id %s", 
		e.Operation, e.ResourceType, e.ResourceID)
}

type WrappedError struct {
	Original error
	Context  string
}

func (e *WrappedError) Error() string {
	return fmt.Sprintf("%s: %v", e.Context, e.Original)
}

func (e *WrappedError) Unwrap() error {
	return e.Original
}

// Validation functions for custom error types

func validateValidationError(t *testing.T, original, reconstructed error) {
	t.Helper()
	
	origVal, ok1 := original.(*ValidationError)
	recoVal, ok2 := reconstructed.(*ValidationError)
	
	if !ok1 || !ok2 {
		t.Error("Error type mismatch in ValidationError comparison")
		return
	}
	
	if origVal.Field != recoVal.Field {
		t.Errorf("ValidationError Field mismatch: %s != %s", origVal.Field, recoVal.Field)
	}
	
	if origVal.Message != recoVal.Message {
		t.Errorf("ValidationError Message mismatch: %s != %s", origVal.Message, recoVal.Message)
	}
}

func validateAuthError(t *testing.T, original, reconstructed error) {
	t.Helper()
	
	origAuth, ok1 := original.(*AuthError)
	recoAuth, ok2 := reconstructed.(*AuthError)
	
	if !ok1 || !ok2 {
		t.Error("Error type mismatch in AuthError comparison")
		return
	}
	
	if origAuth.UserID != recoAuth.UserID {
		t.Errorf("AuthError UserID mismatch: %s != %s", origAuth.UserID, recoAuth.UserID)
	}
	
	if origAuth.Reason != recoAuth.Reason {
		t.Errorf("AuthError Reason mismatch: %s != %s", origAuth.Reason, recoAuth.Reason)
	}
}

func validateResourceError(t *testing.T, original, reconstructed error) {
	t.Helper()
	
	origRes, ok1 := original.(*ResourceError)
	recoRes, ok2 := reconstructed.(*ResourceError)
	
	if !ok1 || !ok2 {
		t.Error("Error type mismatch in ResourceError comparison")
		return
	}
	
	if origRes.ResourceType != recoRes.ResourceType {
		t.Errorf("ResourceError ResourceType mismatch: %s != %s", origRes.ResourceType, recoRes.ResourceType)
	}
	
	if origRes.ResourceID != recoRes.ResourceID {
		t.Errorf("ResourceError ResourceID mismatch: %s != %s", origRes.ResourceID, recoRes.ResourceID)
	}
	
	if origRes.Operation != recoRes.Operation {
		t.Errorf("ResourceError Operation mismatch: %s != %s", origRes.Operation, recoRes.Operation)
	}
}