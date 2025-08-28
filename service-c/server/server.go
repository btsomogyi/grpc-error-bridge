package server

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/btsomogyi/grpc-error-bridge/proto/common"
	"github.com/btsomogyi/grpc-error-bridge/proto/servicec"
	servicecerrors "github.com/btsomogyi/grpc-error-bridge/service-c/errors"
)

// Server implements the ServiceC gRPC service
type Server struct {
	servicec.UnimplementedServiceCServer
	errorMarshaller *ErrorMarshaller
}

// ErrorMarshaller handles error marshalling for Service C
type ErrorMarshaller struct{}

// NewServer creates a new Service C server instance
func NewServer() *Server {
	return &Server{
		errorMarshaller: &ErrorMarshaller{},
	}
}

// ExecuteTask implements the ExecuteTask RPC method
func (s *Server) ExecuteTask(ctx context.Context, req *servicec.ExecuteTaskRequest) (*servicec.ExecuteTaskResponse, error) {
	log.Printf("ExecuteTask called with task_name: %s", req.TaskName)

	// Simulate different error scenarios based on task name
	switch strings.ToLower(req.TaskName) {
	case "fail_execution":
		err := servicecerrors.NewServiceCError(
			servicecerrors.CodeExecutionFailed,
			"Task execution failed due to runtime error",
			servicecerrors.ErrExecutionFailed,
		).WithMetadata("task_name", req.TaskName).WithMetadata("retry_count", "3")
		
		return &servicec.ExecuteTaskResponse{
			Result: &servicec.ExecuteTaskResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	case "not_found":
		err := servicecerrors.NewServiceCError(
			servicecerrors.CodeTaskNotFound,
			fmt.Sprintf("Task '%s' was not found in the registry", req.TaskName),
			servicecerrors.ErrTaskNotFound,
		).WithMetadata("task_name", req.TaskName)
		
		return &servicec.ExecuteTaskResponse{
			Result: &servicec.ExecuteTaskResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	case "insufficient_resources":
		err := servicecerrors.NewServiceCError(
			servicecerrors.CodeInsufficientResources,
			"Insufficient resources to execute the task",
			servicecerrors.ErrInsufficientResources,
		).WithMetadata("required_memory", "2GB").WithMetadata("available_memory", "500MB")
		
		return &servicec.ExecuteTaskResponse{
			Result: &servicec.ExecuteTaskResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	default:
		// Successful execution
		executionTime := time.Duration(rand.Intn(1000)) * time.Millisecond
		taskId := fmt.Sprintf("task_%d", time.Now().UnixNano())
		
		return &servicec.ExecuteTaskResponse{
			Result: &servicec.ExecuteTaskResponse_Success{
				Success: &servicec.ExecuteTaskSuccess{
					TaskResult:       fmt.Sprintf("Task '%s' executed successfully", req.TaskName),
					ExecutionTimeMs:  executionTime.Milliseconds(),
					TaskId:          taskId,
				},
			},
		}, nil
	}
}

// CheckResource implements the CheckResource RPC method
func (s *Server) CheckResource(ctx context.Context, req *servicec.CheckResourceRequest) (*servicec.CheckResourceResponse, error) {
	log.Printf("CheckResource called with resource_name: %s, resource_type: %s", req.ResourceName, req.ResourceType)

	// Simulate different resource scenarios
	switch strings.ToLower(req.ResourceName) {
	case "unavailable_resource":
		err := servicecerrors.NewServiceCError(
			servicecerrors.CodeResourceUnavailable,
			fmt.Sprintf("Resource '%s' of type '%s' is currently unavailable", req.ResourceName, req.ResourceType),
			servicecerrors.ErrResourceUnavailable,
		).WithMetadata("resource_name", req.ResourceName).WithMetadata("resource_type", req.ResourceType)
		
		return &servicec.CheckResourceResponse{
			Result: &servicec.CheckResourceResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	case "missing_resource":
		err := servicecerrors.NewServiceCError(
			servicecerrors.CodeResourceNotFound,
			fmt.Sprintf("Resource '%s' was not found", req.ResourceName),
			servicecerrors.ErrResourceNotFound,
		).WithMetadata("resource_name", req.ResourceName)
		
		return &servicec.CheckResourceResponse{
			Result: &servicec.CheckResourceResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	case "internal_error":
		err := servicecerrors.NewServiceCError(
			servicecerrors.CodeInternalError,
			"An internal error occurred while checking the resource",
			servicecerrors.ErrInternalError,
		).WithMetadata("error_code", "INTERNAL_500")
		
		return &servicec.CheckResourceResponse{
			Result: &servicec.CheckResourceResponse_Error{
				Error: s.errorMarshaller.MarshalError(err),
			},
		}, nil

	default:
		// Successful resource check
		return &servicec.CheckResourceResponse{
			Result: &servicec.CheckResourceResponse_Success{
				Success: &servicec.CheckResourceSuccess{
					IsAvailable: true,
					ResourceInfo: map[string]string{
						"status":        "available",
						"last_checked":  time.Now().Format(time.RFC3339),
						"resource_type": req.ResourceType,
						"version":       "1.0.0",
					},
				},
			},
		}, nil
	}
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

	// Handle ServiceCError specifically
	if scErr, ok := err.(*servicecerrors.ServiceCError); ok {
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
	servicec.RegisterServiceCServer(grpcServer, s)
	
	// Enable reflection for debugging
	reflection.Register(grpcServer)

	log.Printf("Service C server starting on port %d", port)
	return grpcServer.Serve(lis)
}