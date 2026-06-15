package main

import (
	"context"
	"embed"
	"flag"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	userv1 "github.com/southclementide/web-webnoti/backend/internal/gen/api/user/v1"
	"github.com/southclementide/web-webnoti/backend/internal/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/grpclog"
)

// command-line options:
// gRPC server endpoint
var grpcServerEndpoint = flag.String("grpc-server-endpoint", "localhost:9090", "gRPC server endpoint")

const shutdownTimeout = 15 * time.Second

func runUserServer(server *grpc.Server) error {
	lis, err := net.Listen("tcp", *grpcServerEndpoint)
	if err != nil {
		return err
	}

	userv1.RegisterUserServiceServer(server, &user.UserServer{})
	return server.Serve(lis)
}

//go:embed api/user/v1/user.swagger.json
var swaggerSpec embed.FS

const ScalarHTML = `<!DOCTYPE html>
<html>
	<head>
		<title>API Documentation</title>
		<meta charset="utf-8" />
		<meta name="viewport" content="width=device-width, initial-scale=1" />
	</head>
	<body>
		<script id="api-reference" data-url="/openapi.json"></script>
		<script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
	</body>
</html>`

func run() error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	userServer := grpc.NewServer()
	go func() {
		if err := runUserServer(userServer); err != nil {
			grpclog.Fatal(err)
		}
	}()

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	err := userv1.RegisterUserServiceHandlerFromEndpoint(ctx, mux, *grpcServerEndpoint, opts)
	if err != nil {
		return err
	}

	httpMux := http.NewServeMux()

	// Serve raw OpenAPI spec
	httpMux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		data, _ := swaggerSpec.ReadFile("api/user/v1/user.swagger.json")

		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	// Serve Swagger UI
	httpMux.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(ScalarHTML))
	})

	// All other requests go to grpc-gateway
	httpMux.Handle("/", mux)

	httpServer := &http.Server{
		Addr:    ":8081",
		Handler: httpMux,
	}

	go func() {
		grpclog.Infof("HTTP server listening on %s", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			grpclog.Fatalf("HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	grpclog.Infof("receive signal %s, shutting down", sig)

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		grpclog.Errorf("HTTP shutdown error: %v", err)
	}
	grpclog.Info("HTTP server stopped")

	grpcStopped := make(chan struct{})
	go func() {
		userServer.GracefulStop()
		close(grpcStopped)
	}()

	select {
	case <-grpcStopped:
		grpclog.Info("gRPC user server stopped")
	case <-shutdownCtx.Done():
		grpclog.Warning("shutdown timeout exceeded, forcing gRPC stop")
		userServer.Stop() // force stop
	}

	return nil
}

func main() {
	flag.Parse()

	if err := run(); err != nil {
		grpclog.Fatal(err)
	}
}
