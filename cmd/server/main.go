package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/izzamoe/boilerplatemcpgo/internal/calculator"
	"github.com/izzamoe/boilerplatemcpgo/internal/greeter"
	"github.com/izzamoe/boilerplatemcpgo/internal/logging"
	"github.com/izzamoe/boilerplatemcpgo/internal/server"
)

func main() {
	// Parse flags
	logLevel := flag.String("log-level", "info", "Log level (debug, info, warn, error)")
	flag.Parse()

	// Setup logging
	logging.SetLevel(parseLogLevel(*logLevel))
	logging.Info("Starting MCP Hello World Server...")

	// Create components
	calc := calculator.New()
	greet := greeter.New()

	// Create server
	srv := server.New(calc, greet)

	// Register tools
	if err := srv.RegisterTools(); err != nil {
		logging.Error("Failed to register tools: %v", err)
		os.Exit(1)
	}
	logging.Info("Registered 3 tools: hello, greet, calculate")

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logging.Info("Shutdown signal received, stopping...")
		cancel()
	}()

	// Start server
	logging.Info("Server ready, starting MCP stdio transport...")
	if err := srv.GetMCPServer().Run(ctx, &mcp.StdioTransport{}); err != nil {
		logging.Error("Server error: %v", err)
		os.Exit(1)
	}

	logging.Info("Server stopped gracefully")
}

func parseLogLevel(level string) logging.Level {
	switch level {
	case "debug":
		return logging.LevelDebug
	case "warn":
		return logging.LevelWarn
	case "error":
		return logging.LevelError
	default:
		return logging.LevelInfo
	}
}
