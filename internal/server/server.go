package server

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/izzamoe/boilerplatemcpgo/internal/calculator"
	"github.com/izzamoe/boilerplatemcpgo/internal/greeter"
)

type Server struct {
	mcp        *mcp.Server
	calculator *calculator.Calculator
	greeter    *greeter.Greeter
}

func New(calc *calculator.Calculator, greet *greeter.Greeter) *Server {
	impl := &mcp.Implementation{
		Name:    "MCP Hello World Boilerplate",
		Version: "1.0.0",
	}

	opts := &mcp.ServerOptions{
		Instructions: "Simple MCP server with greeting and calculator tools for learning and templates",
		HasTools:     true,
	}

	return &Server{
		mcp:        mcp.NewServer(impl, opts),
		calculator: calc,
		greeter:    greet,
	}
}

func (s *Server) GetMCPServer() *mcp.Server {
	return s.mcp
}
