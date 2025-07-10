package main

import (
	"net"

	port "auth-service/internal/authz/ports"

	proto "auth-service/api/proto/authz"
	transport "auth-service/internal/transport"
	"auth-service/pkg/configs"
	interceptor "auth-service/pkg/infrastructure/grpc"
	"auth-service/pkg/infrastructure/log"

	_ "google.golang.org/genproto/googleapis/rpc/errdetails"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	// Load environment variables.
	if err := godotenv.Load("dev.env"); err != nil {
		panic("Error loading .env file: " + err.Error())
	}
	// Load configs and logger.
	cfg := configs.New() // initialize your config
	logger := log.NewZapImpl(&cfg.Backend)

	// Initialize the port service.
	portService := port.NewService(cfg, logger)

	// Initialize your gRPC service, injecting the port service.
	authzUserService := &transport.MyAuthzUserService{
		AppService: portService,
	}

	authzRoleService := &transport.MyAuthzRoleService{
		AppService: portService,
	}

	// Start gRPC server.
	lis, err := net.Listen("tcp", ":50058")
	if err != nil {
		logger.Fatal("failed to listen: %v", err)
	}
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.UnaryErrorInterceptor), // Register your interceptor here.
	)
	proto.RegisterAuthzUserServiceServer(grpcServer, authzUserService)
	proto.RegisterAuthzRoleServiceServer(grpcServer, authzRoleService)
	logger.Info("Server started on :50058")
	if err := grpcServer.Serve(lis); err != nil {
		logger.Fatal("failed to serve: %v", err)
	}
}
