package server

import (
	"context"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/btsomogyi/grpc-error-bridge/proto/common"
	"github.com/btsomogyi/grpc-error-bridge/proto/serviceb"
	"github.com/btsomogyi/grpc-error-bridge/proto/servicec"
	serviceberrors "github.com/btsomogyi/grpc-error-bridge/service-b/errors"
	servicecerrors "github.com/btsomogyi/grpc-error-bridge/service-c/errors"
)

// Server implements the ServiceB gRPC service
type Server struct {
	serviceb.UnimplementedServiceBServer
	serviceCClient  servicec.ServiceCClient
	errorMarshaller *ErrorMarshaller
}

// ErrorMarshaller handles error marshalling for Service B
type ErrorMarshaller struct{}

// NewServer creates a new Service B server instance
func NewServer(serviceCAddress string) (*Server, error) {
	conn, err := grpc.Dial(serviceCAddress, grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to service C: %v", err)
	}

	return &Server{
		serviceCClient:  servicec.NewServiceCClient(conn),
		errorMarshaller: &ErrorMarshaller{},
	}, nil
}

// ProcessData implements the ProcessData RPC method
func (s *Server) ProcessData(ctx context.Context, req *serviceb.ProcessDataRequest) (*serviceb.ProcessDataResponse, error) {
	log.Printf("ProcessData called with data: %s", req.Data)

	// Simulate different processing scenarios
	switch strings.ToLower(req.Data) {
	case "invalid_data":
		err := serviceberrors.NewServiceBError(
			serviceberrors.CodeInvalidData,
			"The provided data format is invalid",
			serviceberrors.ErrInvalidData,
		).WithMetadata("data_received", req.Data)
		
		return &serviceb.ProcessDataResponse{
			Result: &serviceb.ProcessDataResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	case "processing_failed":
		err := serviceberrors.NewServiceBError(
			serviceberrors.CodeProcessingFailed,
			"Data processing failed due to internal error",
			serviceberrors.ErrProcessingFailed,
		).WithMetadata("data_length", fmt.Sprintf("%d", len(req.Data)))
		
		return &serviceb.ProcessDataResponse{
			Result: &serviceb.ProcessDataResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	case "call_service_c":
		// Call Service C and handle potential errors
		taskResp, err := s.serviceCClient.ExecuteTask(ctx, &servicec.ExecuteTaskRequest{
			TaskName:       "process_from_service_b",
			Parameters:     map[string]string{"source": "service_b", "data": req.Data},
			TimeoutSeconds: 30,
		})
		
		if err != nil {
			// gRPC communication error
			commErr := serviceberrors.NewServiceBError(
				serviceberrors.CodeServiceCommunication,
				fmt.Sprintf("Failed to communicate with Service C: %v", err),
				serviceberrors.ErrServiceCommunication,
			)
			
			return &serviceb.ProcessDataResponse{
				Result: &serviceb.ProcessDataResponse_Error{
					Error: s.errorMarshaller.MarshalError(commErr),
				},
			}, nil
		}
		
		// Check if Service C returned an error
		if errorResp := taskResp.GetError(); errorResp != nil {
			// Propagate the Service C error
			propagatedErr := s.propagateServiceCError(errorResp)
			return &serviceb.ProcessDataResponse{
				Result: &serviceb.ProcessDataResponse_Error{
					Error: s.errorMarshaller.MarshalError(propagatedErr),
				},
			}, nil
		}
		
		// Success case with Service C result
		success := taskResp.GetSuccess()
		return &serviceb.ProcessDataResponse{
			Result: &serviceb.ProcessDataResponse_Success{
				Success: &serviceb.ProcessDataSuccess{
					ProcessedData: fmt.Sprintf("Processed via Service C: %s", success.TaskResult),
					ProcessingId:  success.TaskId,
				},
			},
		}, nil

	default:
		// Normal processing
		processedData := fmt.Sprintf("Processed: %s at %s", req.Data, time.Now().Format(time.RFC3339))
		processingId := fmt.Sprintf("proc_%d", time.Now().UnixNano())
		
		return &serviceb.ProcessDataResponse{
			Result: &serviceb.ProcessDataResponse_Success{
				Success: &serviceb.ProcessDataSuccess{
					ProcessedData: processedData,
					ProcessingId:  processingId,
				},
			},
		}, nil
	}
}

// ValidateInput implements the ValidateInput RPC method
func (s *Server) ValidateInput(ctx context.Context, req *serviceb.ValidateInputRequest) (*serviceb.ValidateInputResponse, error) {
	log.Printf("ValidateInput called with input: %s", req.Input)

	// Simulate different validation scenarios
	switch strings.ToLower(req.Input) {
	case "invalid_format":
		err := serviceberrors.NewServiceBError(
			serviceberrors.CodeInvalidInput,
			"Input format is invalid for processing",
			serviceberrors.ErrInvalidInput,
		).WithMetadata("input", req.Input).WithMetadata("expected_format", "alphanumeric")
		
		return &serviceb.ValidateInputResponse{
			Result: &serviceb.ValidateInputResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	case "validation_failed":
		err := serviceberrors.NewServiceBError(
			serviceberrors.CodeValidationFailed,
			"Input validation failed against business rules",
			serviceberrors.ErrValidationFailed,
		).WithMetadata("input", req.Input).WithMetadata("rules_failed", "length,format")
		
		return &serviceb.ValidateInputResponse{
			Result: &serviceb.ValidateInputResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	case "check_resource":
		// Call Service C to check resource and handle errors
		resourceResp, err := s.serviceCClient.CheckResource(ctx, &servicec.CheckResourceRequest{
			ResourceName: "validation_resource",
			ResourceType: "validator",
		})
		
		if err != nil {
			// gRPC communication error
			commErr := serviceberrors.NewServiceBError(
				serviceberrors.CodeServiceCommunication,
				fmt.Sprintf("Failed to check resource in Service C: %v", err),
				serviceberrors.ErrServiceCommunication,
			)
			
			return &serviceb.ValidateInputResponse{
				Result: &serviceb.ValidateInputResponse_Error{
					Error: s.errorMarshaller.MarshalError(commErr),
				},
			}, nil
		}
		
		// Check if Service C returned an error
		if errorResp := resourceResp.GetError(); errorResp != nil {
			// Propagate the Service C error
			propagatedErr := s.propagateServiceCError(errorResp)
			return &serviceb.ValidateInputResponse{
				Result: &serviceb.ValidateInputResponse_Error{
					Error: s.errorMarshaller.MarshalError(propagatedErr),
				},
			}, nil
		}
		
		// Success case
		return &serviceb.ValidateInputResponse{
			Result: &serviceb.ValidateInputResponse_Success{
				Success: &serviceb.ValidateInputSuccess{
					IsValid:            true,
					ValidationMessages: []string{"Resource check passed", "Input format is valid"},
				},
			},
		}, nil

	default:
		// Normal validation success
		return &serviceb.ValidateInputResponse{
			Result: &serviceb.ValidateInputResponse_Success{
				Success: &serviceb.ValidateInputSuccess{
					IsValid:            true,
					ValidationMessages: []string{"Input is valid", "All validation rules passed"},
				},
			},
		}, nil
	}
}

// propagateServiceCError converts a Service C error into a Service B error context
func (s *Server) propagateServiceCError(errorDetail *common.ErrorDetail) error {
	// Try to reconstruct the original Service C error
	if scErr := s.unmarshalServiceCError(errorDetail); scErr != nil {
		// Wrap it in a Service B communication error
		return serviceberrors.NewServiceBError(
			serviceberrors.CodeServiceCommunication,
			fmt.Sprintf("Service C error: %s", scErr.Error()),
			scErr,
		).WithMetadata("service_c_error_code", errorDetail.ErrorCode).
			WithMetadata("service_c_error_type", errorDetail.ErrorType)
	}
	
	// Fall back to generic error
	return serviceberrors.NewServiceBError(
		serviceberrors.CodeServiceCommunication,
		fmt.Sprintf("Service C error: %s", errorDetail.ErrorMessage),
		serviceberrors.ErrServiceCommunication,
	)
}

// unmarshalServiceCError attempts to reconstruct a Service C error from ErrorDetail
func (s *Server) unmarshalServiceCError(errorDetail *common.ErrorDetail) error {
	if errorDetail.ErrorCode == "" {
		return nil
	}
	
	// Convert the error code back to Service C error code type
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
	
	return nil
}

// MarshalError converts a Go error into a protobuf ErrorDetail
func (em *ErrorMarshaller) MarshalError(err error) *common.ErrorDetail {
	if err == nil {
		return nil
	}

	errorDetail := &common.ErrorDetail{
		ErrorMessage: err.Error(),
		Metadata:     make(map[string]string),
	}

	// Handle ServiceBError specifically
	if sbErr, ok := err.(*serviceberrors.ServiceBError); ok {
		errorDetail.ErrorType = "ServiceBError"
		errorDetail.ErrorCode = string(sbErr.Code)
		for k, v := range sbErr.Metadata {
			errorDetail.Metadata[k] = v
		}
	} else if scErr, ok := err.(*servicecerrors.ServiceCError); ok {
		// Handle propagated Service C errors
		errorDetail.ErrorType = "ServiceCError"
		errorDetail.ErrorCode = string(scErr.Code)
		for k, v := range scErr.Metadata {
			errorDetail.Metadata[k] = v
		}
	} else {
		errorDetail.ErrorType = fmt.Sprintf("%T", err)
	}

	return errorDetail
}

// Start starts the gRPC server on the specified port
func (s *Server) Start(port int) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %v", port, err)
	}

	grpcServer := grpc.NewServer()
	serviceb.RegisterServiceBServer(grpcServer, s)
	
	// Enable reflection for debugging
	reflection.Register(grpcServer)

	log.Printf("Service B server starting on port %d", port)
	return grpcServer.Serve(lis)
}