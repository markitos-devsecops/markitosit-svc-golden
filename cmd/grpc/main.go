package main

import (
	"degops-svc-golden/internal/infrastructure/clients"
	"degops-svc-golden/internal/infrastructure/gapi"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"google.golang.org/grpc"
)

var (
	ErrServerAddressRequired = errors.New("SERVER_ADDRESS is required")
	ErrDatabaseDSNRequired   = errors.New("DATABASE_DSN is required")
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	serverAddress, err := requiredEnvironment("SERVER_ADDRESS")
	if err != nil {
		return err
	}

	databaseDSN, err := requiredEnvironment("DATABASE_DSN")
	if err != nil {
		return err
	}

	repository, err := clients.NewPostgresRepository(databaseDSN)
	if err != nil {
		return fmt.Errorf("create postgres repository: %w", err)
	}

	listener, err := net.Listen("tcp", serverAddress)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", serverAddress, err)
	}

	server := grpc.NewServer()
	gapi.RegisterChangeServiceServer(server, gapi.NewServer(repository))

	log.Printf("gRPC server listening on %s", serverAddress)
	if err := server.Serve(listener); err != nil {
		return fmt.Errorf("serve gRPC: %w", err)
	}

	return nil
}

func requiredEnvironment(name string) (string, error) {
	value, ok := os.LookupEnv(name)
	if !ok || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%s is required", name)
	}

	return value, nil
}
