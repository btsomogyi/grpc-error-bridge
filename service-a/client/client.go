package client

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"

	"github.com/btsomogyi/grpc-error-bridge/proto/common"
	"github.com/btsomogyi/grpc-error-bridge/proto/serviceb"
	serviceberrors "github.com/btsomogyi/grpc-error-bridge/service-b/errors"
	servicecerrors "github.com/btsomogyi/grpc-error-bridge/service-c/errors"
)

// Client wraps the Service B gRPC client and provides error reconstruction
type Client struct {
	serviceBClient  serviceb.ServiceBClient
	conn           *grpc.ClientConn
	errorUnmarshaller *ErrorUnmarshaller
}

// ErrorUnmarshaller handles error unmarshalling for Service A
type ErrorUnmarshaller struct{}

// NewClient creates a new Service A client that connects to Service B
func NewClient(serviceBAddress string) (*Client, error) {
	conn, err := grpc.Dial(serviceBAddress, grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to service B: %v", err)
	}

	return &Client{
		serviceBClient:    serviceb.NewServiceBClient(conn),
		conn:             conn,
		errorUnmarshaller: &ErrorUnmarshaller{},
	}, nil
}

// Close closes the gRPC connection
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// ProcessDataDemo demonstrates calling Service B's ProcessData endpoint
func (c *Client) ProcessDataDemo(data string, options map[string]string) error {
	log.Printf("=== ProcessData Demo: %s ===", data)
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := c.serviceBClient.ProcessData(ctx, &serviceb.ProcessDataRequest{
		Data:    data,
		Options: options,
	})

	if err != nil {
		log.Printf("gRPC communication error: %v", err)
		return err
	}

	// Check if the response contains an error
	if errorResp := resp.GetError(); errorResp != nil {
		log.Printf("Received error response from Service B:")
		log.Printf("  Type: %s", errorResp.ErrorType)
		log.Printf("  Code: %s", errorResp.ErrorCode)
		log.Printf("  Message: %s", errorResp.ErrorMessage)
		log.Printf("  Metadata: %v", errorResp.Metadata)
		
		// Reconstruct the original error
		reconstructedErr := c.errorUnmarshaller.UnmarshalError(errorResp)
		log.Printf("Reconstructed error: %v", reconstructedErr)
		
		// Demonstrate error comparison with sentinel errors
		c.demonstrateErrorComparison(reconstructedErr)
		
		return reconstructedErr
	}

	// Success case
	success := resp.GetSuccess()
	log.Printf("Success! Processed data: %s", success.ProcessedData)
	log.Printf("Processing ID: %s", success.ProcessingId)
	
	return nil
}

// ValidateInputDemo demonstrates calling Service B's ValidateInput endpoint
func (c *Client) ValidateInputDemo(input string, rules []string) error {
	log.Printf("=== ValidateInput Demo: %s ===", input)
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := c.serviceBClient.ValidateInput(ctx, &serviceb.ValidateInputRequest{
		Input:           input,
		ValidationRules: rules,
	})

	if err != nil {
		log.Printf("gRPC communication error: %v", err)
		return err
	}

	// Check if the response contains an error
	if errorResp := resp.GetError(); errorResp != nil {
		log.Printf("Received error response from Service B:")
		log.Printf("  Type: %s", errorResp.ErrorType)
		log.Printf("  Code: %s", errorResp.ErrorCode)
		log.Printf("  Message: %s", errorResp.ErrorMessage)
		log.Printf("  Metadata: %v", errorResp.Metadata)
		
		// Reconstruct the original error
		reconstructedErr := c.errorUnmarshaller.UnmarshalError(errorResp)
		log.Printf("Reconstructed error: %v", reconstructedErr)
		
		// Demonstrate error comparison with sentinel errors
		c.demonstrateErrorComparison(reconstructedErr)
		
		return reconstructedErr
	}

	// Success case
	success := resp.GetSuccess()
	log.Printf("Validation successful! Valid: %t", success.IsValid)
	log.Printf("Messages: %v", success.ValidationMessages)
	
	return nil
}

// demonstrateErrorComparison shows how to compare reconstructed errors with sentinel errors
func (c *Client) demonstrateErrorComparison(err error) {
	log.Printf("=== Error Comparison Demo ===")
	
	// Check if it's a Service B error
	if sbErr, ok := err.(*serviceberrors.ServiceBError); ok {
		log.Printf("This is a Service B error with code: %s", sbErr.Code)
		
		// Compare with sentinel errors using errors.Is
		switch {
		case errors.Is(sbErr.Cause, serviceberrors.ErrInvalidData):
			log.Printf("✓ Detected ErrInvalidData sentinel error")
		case errors.Is(sbErr.Cause, serviceberrors.ErrProcessingFailed):
			log.Printf("✓ Detected ErrProcessingFailed sentinel error")
		case errors.Is(sbErr.Cause, serviceberrors.ErrValidationFailed):
			log.Printf("✓ Detected ErrValidationFailed sentinel error")
		case errors.Is(sbErr.Cause, serviceberrors.ErrInvalidInput):
			log.Printf("✓ Detected ErrInvalidInput sentinel error")
		case errors.Is(sbErr.Cause, serviceberrors.ErrServiceCommunication):
			log.Printf("✓ Detected ErrServiceCommunication sentinel error")
			// This might wrap a Service C error
			if scErr, ok := sbErr.Cause.(*servicecerrors.ServiceCError); ok {
				log.Printf("  Wrapped Service C error with code: %s", scErr.Code)
				c.demonstrateServiceCErrorComparison(scErr)
			}
		case errors.Is(sbErr.Cause, serviceberrors.ErrTimeout):
			log.Printf("✓ Detected ErrTimeout sentinel error")
		}
	} else if scErr, ok := err.(*servicecerrors.ServiceCError); ok {
		log.Printf("This is a Service C error with code: %s", scErr.Code)
		c.demonstrateServiceCErrorComparison(scErr)
	} else {
		log.Printf("Unknown error type: %T", err)
	}
}

// demonstrateServiceCErrorComparison shows how to compare Service C errors
func (c *Client) demonstrateServiceCErrorComparison(scErr *servicecerrors.ServiceCError) {
	log.Printf("=== Service C Error Comparison ===")
	
	switch {
	case errors.Is(scErr.Cause, servicecerrors.ErrExecutionFailed):
		log.Printf("✓ Detected ErrExecutionFailed sentinel error")
	case errors.Is(scErr.Cause, servicecerrors.ErrTaskNotFound):
		log.Printf("✓ Detected ErrTaskNotFound sentinel error")
	case errors.Is(scErr.Cause, servicecerrors.ErrResourceUnavailable):
		log.Printf("✓ Detected ErrResourceUnavailable sentinel error")
	case errors.Is(scErr.Cause, servicecerrors.ErrResourceNotFound):
		log.Printf("✓ Detected ErrResourceNotFound sentinel error")
	case errors.Is(scErr.Cause, servicecerrors.ErrInsufficientResources):
		log.Printf("✓ Detected ErrInsufficientResources sentinel error")
	case errors.Is(scErr.Cause, servicecerrors.ErrInternalError):
		log.Printf("✓ Detected ErrInternalError sentinel error")
	}
}

// UnmarshalError reconstructs the original error from protobuf ErrorDetail
func (eu *ErrorUnmarshaller) UnmarshalError(errorDetail *common.ErrorDetail) error {
	if errorDetail == nil {
		return nil
	}

	// Try to reconstruct Service B errors
	if errorDetail.ErrorType == "ServiceBError" && errorDetail.ErrorCode != "" {
		sbErrorCode := serviceberrors.ErrorCode(errorDetail.ErrorCode)
		
		// Get the sentinel error
		if sentinelErr := serviceberrors.FromErrorCode(sbErrorCode); sentinelErr != nil {
			// Create a structured Service B error
			sbErr := serviceberrors.NewServiceBError(
				sbErrorCode,
				errorDetail.ErrorMessage,
				sentinelErr,
			)
			
			// Restore metadata
			for k, v := range errorDetail.Metadata {
				sbErr.WithMetadata(k, v)
			}
			
			return sbErr
		}
	}
	
	// Try to reconstruct Service C errors
	if errorDetail.ErrorType == "ServiceCError" && errorDetail.ErrorCode != "" {
		scErrorCode := servicecerrors.ErrorCode(errorDetail.ErrorCode)
		
		// Get the sentinel error
		if sentinelErr := servicecerrors.FromErrorCode(scErrorCode); sentinelErr != nil {
			// Create a structured Service C error
			scErr := servicecerrors.NewServiceCError(
				scErrorCode,
				errorDetail.ErrorMessage,
				sentinelErr,
			)
			
			// Restore metadata
			for k, v := range errorDetail.Metadata {
				scErr.WithMetadata(k, v)
			}
			
			return scErr
		}
	}

	// Fall back to a generic error
	return &GenericError{
		Type:     errorDetail.ErrorType,
		Message:  errorDetail.ErrorMessage,
		Code:     errorDetail.ErrorCode,
		Metadata: errorDetail.Metadata,
	}
}

// GenericError represents a generic reconstructed error
type GenericError struct {
	Type     string            `json:"type"`
	Message  string            `json:"message"`
	Code     string            `json:"code"`
	Metadata map[string]string `json:"metadata"`
}

func (e *GenericError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("[%s] %s", e.Code, e.Message)
	}
	return e.Message
}

// RunDemo executes a comprehensive demonstration of the error bridge
func (c *Client) RunDemo() {
	log.Printf("=== gRPC Error Bridge Demonstration ===")
	log.Printf("Service A (client) -> Service B -> Service C")
	log.Printf("")

	demos := []struct {
		name     string
		function func() error
	}{
		{
			"Normal Processing",
			func() error { return c.ProcessDataDemo("normal_data", nil) },
		},
		{
			"Invalid Data Error",
			func() error { return c.ProcessDataDemo("invalid_data", nil) },
		},
		{
			"Processing Failed Error",
			func() error { return c.ProcessDataDemo("processing_failed", nil) },
		},
		{
			"Service C Call (Success)",
			func() error { return c.ProcessDataDemo("call_service_c", nil) },
		},
		{
			"Normal Validation",
			func() error { return c.ValidateInputDemo("valid_input", []string{"format", "length"}) },
		},
		{
			"Invalid Format Error",
			func() error { return c.ValidateInputDemo("invalid_format", []string{"format"}) },
		},
		{
			"Validation Failed Error",
			func() error { return c.ValidateInputDemo("validation_failed", []string{"business_rules"}) },
		},
		{
			"Resource Check (Success)",
			func() error { return c.ValidateInputDemo("check_resource", []string{"resource"}) },
		},
	}

	for i, demo := range demos {
		log.Printf("\n--- Demo %d: %s ---", i+1, demo.name)
		if err := demo.function(); err != nil {
			log.Printf("Demo completed with error: %v", err)
		} else {
			log.Printf("Demo completed successfully")
		}
		log.Printf("")
	}
}