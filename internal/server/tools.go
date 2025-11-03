package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Input types
type GreetInput struct {
	Name     string  `json:"name" jsonschema:"required,Name of the person to greet"`
	Language *string `json:"language,omitempty" jsonschema:"Language code: en, es, fr, id (default: en)"`
}

type CalculateInput struct {
	Operation string  `json:"operation" jsonschema:"required,Operation: add, subtract, multiply, divide"`
	A         float64 `json:"a" jsonschema:"required,First number"`
	B         float64 `json:"b" jsonschema:"required,Second number"`
}

// Output types
type GreetOutput struct {
	Greeting string `json:"greeting"`
}

type CalculateOutput struct {
	Result    float64 `json:"result"`
	Operation string  `json:"operation"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
}

func (s *Server) RegisterTools() error {
	// Tool 1: hello - Simple greeting
	mcp.AddTool(s.mcp, &mcp.Tool{
		Name:        "hello",
		Description: "Simple hello world greeting from the MCP server",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: "Hello from MCP Server! 👋\n\nThis is a simple boilerplate template for building MCP servers in Go.",
				},
			},
		}, nil, nil
	})

	// Tool 2: greet - Personalized greeting
	mcp.AddTool(s.mcp, &mcp.Tool{
		Name:        "greet",
		Description: "Greet a person by name in different languages. Use this to create personalized greetings.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input GreetInput) (*mcp.CallToolResult, GreetOutput, error) {
		if input.Name == "" {
			return nil, GreetOutput{}, fmt.Errorf("name is required")
		}

		language := "en"
		if input.Language != nil {
			language = *input.Language
		}

		greeting := s.greeter.Greet(input.Name, language)

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: greeting,
				},
			},
		}, GreetOutput{Greeting: greeting}, nil
	})

	// Tool 3: calculate - Basic calculator
	mcp.AddTool(s.mcp, &mcp.Tool{
		Name:        "calculate",
		Description: "Perform basic arithmetic operations (add, subtract, multiply, divide) on two numbers",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input CalculateInput) (*mcp.CallToolResult, CalculateOutput, error) {
		result, err := s.calculator.Calculate(input.Operation, input.A, input.B)
		if err != nil {
			return nil, CalculateOutput{}, err
		}

		output := fmt.Sprintf("%.2f %s %.2f = %.2f",
			input.A,
			operationSymbol(input.Operation),
			input.B,
			result,
		)

		return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: output,
					},
				},
			}, CalculateOutput{
				Result:    result,
				Operation: input.Operation,
				A:         input.A,
				B:         input.B,
			}, nil
	})

	return nil
}

func operationSymbol(op string) string {
	switch op {
	case "add":
		return "+"
	case "subtract":
		return "-"
	case "multiply":
		return "×"
	case "divide":
		return "÷"
	default:
		return op
	}
}
