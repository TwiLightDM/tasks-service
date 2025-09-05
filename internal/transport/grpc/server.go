package grpc

import (
	"fmt"
	taskpb "github.com/TwiLightDM/project-protos/proto/task"
	userpb "github.com/TwiLightDM/project-protos/proto/user"
	"github.com/TwiLightDM/tasks-service/internal/task"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
)

func RunGRPC(svc task.Service, uc userpb.UserServiceClient) error {
	listener, err := net.Listen("tcp", ":50052")
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	grpcSrv := grpc.NewServer()

	taskpb.RegisterTaskServiceServer(grpcSrv, NewHandler(svc, uc))

	fmt.Println("gRPC server is running on :50052")
	if err = grpcSrv.Serve(listener); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}

func NewUserClient(addr string) (userpb.UserServiceClient, *grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to user service: %w", err)
	}

	client := userpb.NewUserServiceClient(conn)
	return client, conn, nil
}
