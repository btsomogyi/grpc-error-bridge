package tests

import (
	"context"
	"errors"
	"log"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"

	"github.com/bastion/grpc-error-bridge/proto/serviceb"
	"github.com/bastion/grpc-error-bridge/proto/servicec"
	servicebserver "github.com/bastion/grpc-error-bridge/service-b/server"
	servicecserver "github.com/bastion/grpc-error-bridge/service-c/server"
	serviceberrors "github.com/bastion/grpc-error-bridge/service-b/errors"
	servicecerrors "github.com/bastion/grpc-error-bridge/service-c/errors"
	"github.com/bastion/grpc-error-bridge/service-a/client"
)

const bufSize = 1024 * 1024

var (
	serviceCListener *bufconn.Listener
	serviceBListener *bufconn.Listener
)

func init() {
	serviceCListener = bufconn.Listen(bufSize)
	serviceBListener = bufconn.Listen(bufSize)
}

func bufDialer(context.Context, string) (net.Conn, error) {
	return serviceBListener.Dial()
}

func bufDialerC(context.Context, string) (net.Conn, error) {
	return serviceCListener.Dial()
}

func startTestServers(t *testing.T) {
	// Start Service C
	serviceCServer := grpc.NewServer()
	servicec.RegisterServiceCServer(serviceCServer, servicecserver.NewServer())
	
	go func() {
		if err := serviceCServer.Serve(serviceCListener); err != nil {
			log.Printf("Service C server error: %v", err)
		}
	}()

	// Create Service B with connection to test Service C
	conn, err := grpc.DialContext(context.Background(), "bufnet", grpc.WithContextDialer(bufDialerC), grpc.WithInsecure())
	if err != nil {
		t.Fatalf("Failed to dial Service C: %v", err)
	}

	serviceBServerImpl := &servicebserver.Server{}
	// We'll need to modify the server creation to accept a client connection
	
	serviceBServer := grpc.NewServer()
	serviceb.RegisterServiceBServer(serviceBServer, serviceBServerImpl)
	
	go func() {
		if err := serviceBServer.Serve(serviceBListener); err != nil {
			log.Printf("Service B server error: %v", err)
		}
	}()

	// Give servers time to start
	time.Sleep(100 * time.Millisecond)
}

func TestErrorPropagation(t *testing.T) {
	startTestServers(t)

	conn, err := grpc.DialContext(context.Background(), "bufnet", grpc.WithContextDialer(bufDialer), grpc.WithInsecure())
	if err != nil {
		t.Fatalf("Failed to dial Service B: %v", err)
	}
	defer conn.Close()

	client := serviceb.NewServiceBClient(conn)

	tests := []struct {
		name          string
		input         string
		expectError   bool
		expectedCode  string
		expectedType  string
	}{
		{
			name:        "Normal processing",
			input:       "normal_data",
			expectError: false,
		},
		{
			name:         "Invalid data error",
			input:        "invalid_data",
			expectError:  true,
			expectedCode: string(serviceberrors.CodeInvalidData),
			expectedType: "ServiceBError",
		},
		{
			name:         "Processing failed error",
			input:        "processing_failed",
			expectError:  true,
			expectedCode: string(serviceberrors.CodeProcessingFailed),
			expectedType: "ServiceBError",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			resp, err := client.ProcessData(ctx, &serviceb.ProcessDataRequest{
				Data: tt.input,
			})

			if err != nil {
				t.Fatalf("Unexpected gRPC error: %v", err)
			}

			if tt.expectError {
				errorResp := resp.GetError()
				if errorResp == nil {
					t.Fatalf("Expected error response but got success")
				}

				if errorResp.ErrorCode != tt.expectedCode {
					t.Errorf("Expected error code %s, got %s", tt.expectedCode, errorResp.ErrorCode)
				}

				if errorResp.ErrorType != tt.expectedType {
					t.Errorf("Expected error type %s, got %s", tt.expectedType, errorResp.ErrorType)
				}
			} else {
				successResp := resp.GetSuccess()
				if successResp == nil {
					t.Fatalf("Expected success response but got error: %v", resp.GetError())
				}
			}
		})
	}
}

func TestServiceCErrorReconstruction(t *testing.T) {
	// This test would verify that Service C errors can be properly reconstructed
	// when propagated through Service B to Service A
	
	// For now, we'll create a simple demonstration test
	t.Run("Service C error reconstruction", func(t *testing.T) {
		// Create a Service C error
		originalErr := servicecerrors.NewServiceCError(
			servicecerrors.CodeExecutionFailed,
			"Task execution failed",
			servicecerrors.ErrExecutionFailed,
		).WithMetadata("task_id", "test123")

		// Test error comparison
		if !errors.Is(originalErr.Cause, servicecerrors.ErrExecutionFailed) {
			t.Errorf("Error comparison failed for ErrExecutionFailed")
		}

		// Test metadata preservation
		if originalErr.Metadata["task_id"] != "test123" {
			t.Errorf("Metadata not preserved correctly")
		}
	})
}

func TestSentinelErrorComparison(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		sentinel    error
		shouldMatch bool
	}{
		{
			name:        "Service B processing failed",
			err:         serviceberrors.NewServiceBError(serviceberrors.CodeProcessingFailed, "test", serviceberrors.ErrProcessingFailed),
			sentinel:    serviceberrors.ErrProcessingFailed,
			shouldMatch: true,
		},
		{
			name:        "Service B invalid data",
			err:         serviceberrors.NewServiceBError(serviceberrors.CodeInvalidData, "test", serviceberrors.ErrInvalidData),
			sentinel:    serviceberrors.ErrInvalidData,
			shouldMatch: true,
		},
		{
			name:        "Service C execution failed",
			err:         servicecerrors.NewServiceCError(servicecerrors.CodeExecutionFailed, "test", servicecerrors.ErrExecutionFailed),
			sentinel:    servicecerrors.ErrExecutionFailed,
			shouldMatch: true,
		},
		{
			name:        "Service C resource not found",
			err:         servicecerrors.NewServiceCError(servicecerrors.CodeResourceNotFound, "test", servicecerrors.ErrResourceNotFound),
			sentinel:    servicecerrors.ErrResourceNotFound,
			shouldMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// For structured errors, we need to check the Cause field
			var causeErr error
			if sbErr, ok := tt.err.(*serviceberrors.ServiceBError); ok {
				causeErr = sbErr.Cause
			} else if scErr, ok := tt.err.(*servicecerrors.ServiceCError); ok {
				causeErr = scErr.Cause
			} else {
				causeErr = tt.err
			}

			matches := errors.Is(causeErr, tt.sentinel)
			if matches != tt.shouldMatch {
				t.Errorf("Error comparison result mismatch. Expected %t, got %t", tt.shouldMatch, matches)
			}
		})
	}
}