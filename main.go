package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"net"
)

func main() {
	cfg := defaultConfig()

	logger, logFileHandle, err := newLogger(cfg.LogLevel, cfg.LogDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = logFileHandle.Close() }()

	addr := fmt.Sprintf(":%d", cfg.PortNo)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to listen on %s: %v\n", addr, err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := newTCPServer(cfg, logger)
	fmt.Printf("Server is ready to receive on localhost:%d\n", cfg.PortNo)

	if err := srv.serve(ctx, ln); err != nil {
		fmt.Fprintf(os.Stderr, "server exited with error: %v\n", err)
		os.Exit(1)
	}
}