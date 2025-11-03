# MCP Hello World Boilerplate

A simple, clean boilerplate for building MCP (Model Context Protocol) servers in Go. Perfect for learning or as a starting point for new MCP projects.

## ✨ Features

- 🎯 **3 Example Tools** - Hello, Greet, Calculate
- 🏗️ **Clean Architecture** - Proper separation of concerns
- 📦 **Ready to Use** - Build and run immediately
- 🔧 **Easy to Extend** - Add your own tools easily
- 📝 **Well Documented** - Clear code and comments
- 🚀 **Production Ready** - Error handling, logging, graceful shutdown

## 🚀 Quick Start

### Prerequisites

- Go 1.24 or higher
- Claude Desktop or VSCode with MCP support

### Installation

```bash
# Clone or download this boilerplate
cd mcp-hello-boilerplate

# Download dependencies
go mod download

# Build
make build

# Run
./bin/server --log-level debug
```

### Configuration

#### Claude Desktop

Add to `~/Library/Application Support/Claude/claude_desktop_config.json` (macOS) or `%APPDATA%\Claude\claude_desktop_config.json` (Windows):

```json
{
  "mcpServers": {
    "hello-world": {
      "command": "/absolute/path/to/bin/server",
      "args": ["--log-level", "info"]
    }
  }
}
```

#### VSCode

Create `.vscode/mcp.json`:

```json
{
  "servers": {
    "hello-world": {
      "type": "stdio",
      "command": "/absolute/path/to/bin/server",
      "args": ["--log-level", "debug"]
    }
  }
}
```

## 🔧 Available Tools

### 1. hello
Simple greeting from the server.

**Usage:**
```
Ask: "Say hello"
Response: "Hello from MCP Server! 👋"
```

### 2. greet
Personalized greeting in multiple languages.

**Parameters:**
- `name` (required): Name to greet
- `language` (optional): Language code (en, es, fr, id)

**Usage:**
```
Ask: "Greet John in Spanish"
Response: "Hola, John! 👋"
```

### 3. calculate
Basic arithmetic operations.

**Parameters:**
- `operation` (required): add, subtract, multiply, divide
- `a` (required): First number
- `b` (required): Second number

**Usage:**
```
Ask: "Calculate 15 + 27"
Response: "15.00 + 27.00 = 42.00"
```

## 🛠️ Development

### Build Commands

```bash
# Build the server
make build

# Run with debug logging
make run

# Format code
make fmt

# Tidy dependencies
make tidy

# Run tests
make test

# Clean build artifacts
make clean

# Show all commands
make help
```

### Adding Your Own Tools

1. Add business logic in `internal/yourmodule/`
2. Add tool handler in `internal/server/tools.go`
3. Register in `RegisterTools()` method
4. Update README.md

**Example:**

```go
// In internal/server/tools.go
mcp.AddTool(s.mcp, &mcp.Tool{
    Name:        "your_tool",
    Description: "What your tool does",
}, func(ctx context.Context, req *mcp.CallToolRequest, input YourInput) (*mcp.CallToolResult, YourOutput, error) {
    result := yourModule.DoSomething(input)
    
    return &mcp.CallToolResult{
        Content: []mcp.Content{
            &mcp.TextContent{Text: result},
        },
    }, YourOutput{Data: result}, nil
})
```

## 📁 Project Structure

```
mcp-hello-boilerplate/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── server/                 # MCP server
│   │   ├── server.go          # Server wrapper
│   │   └── tools.go           # Tool handlers
│   ├── calculator/            # Calculator logic
│   ├── greeter/               # Greeter logic
│   ├── logging/               # Logger
│   └── models/                # Data types
├── go.mod                      # Go module
├── Makefile                    # Build automation
└── README.md                   # This file
```

## 🎯 Use Cases

This boilerplate is perfect for:

- **Learning** - Understand MCP server basics
- **Prototyping** - Quick proof of concept
- **Templates** - Starting point for new projects
- **Examples** - Reference implementation

## 🔒 Security Notes

- Always validate inputs
- Handle errors gracefully
- Use environment variables for secrets (not hardcoded)
- Be careful with file system access
- Rate limit expensive operations

## 📚 Resources

- **MCP Protocol:** https://modelcontextprotocol.io/
- **Go SDK:** https://github.com/modelcontextprotocol/go-sdk
- **Go Documentation:** https://go.dev/doc/

## 🤝 Contributing

This is a boilerplate template. Feel free to:
- Fork and customize for your needs
- Share improvements
- Use as base for your projects

## 📄 License

MIT License - Use freely for any purpose

## 🎉 Next Steps

1. **Customize** - Modify tools for your use case
2. **Extend** - Add more tools and features
3. **Deploy** - Build and distribute your server
4. **Share** - Help others learn MCP

---

**Built with ❤️ for the MCP community**
