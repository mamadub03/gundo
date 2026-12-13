package main

import (
	// used to manage the lifecycle of the server and handle requests
	"context"
	"flag"
	"log"
	"net/http"
	"time"

	"gundo/internal/controller"
	"gundo/internal/github"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// based off quickstart.md from Go MCP SDK
// https://github.com/modelcontextprotocol/go-sdk/blob/main/docs/quick_start.md

type Input struct {
	// define the fields of the input struct
	Name string `json:"name" jsonschema:"the name of the person to greet"`
}

type Output struct {
	// define the fields of the output struct
	Greeting string `json:"greeting" jsonschema:"the greeting to tell to the user"`
}

// EmptyInput represents tools that accept an empty JSON object, such as
// get_time and list_agents. The SDK infers their input schema from this type.
type EmptyInput struct{}

type timeOutput struct {
	CurrentTime string `json:"current_time" jsonschema:"the current time"`
}

// ctx = manages request lifecycle
// req = gives access to mcp request
// input contains the decoded tool args recieved from request
func SayHello(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	Output,
	error,
) {
	return nil, Output{
		Greeting: "Whats up, " + input.Name + "!",
	}, nil
}

func GetTime(ctx context.Context, req *mcp.CallToolRequest, input EmptyInput) (
	*mcp.CallToolResult,
	timeOutput,
	error,
) {
	return nil, timeOutput{
		CurrentTime: time.Now().Format(time.RFC1123),
	}, nil
}

// newServer registers tools without starting a transport, so tests can connect directly.
func newServer() *mcp.Server {
	return newServerWithBackend(simulationBackend{})
}

func newServerWithBackend(backend actionBackend) *mcp.Server {
	name := "gundo-simulation"
	if !backend.Simulated() {
		name = "gundo-live"
	}
	server := mcp.NewServer(&mcp.Implementation{Name: name, Version: "v0.2.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "greet", Description: "say hi"}, SayHello)
	mcp.AddTool(server, &mcp.Tool{Name: "get_time", Description: "get the current time"}, GetTime)
	// Keep the original learning tools and add the Gundo tools alongside them.
	registerGundoTools(server, backend)
	return server
}

func main() {
	// Claude Desktop launches this executable itself. With no flags, it uses
	// stdin/stdout to exchange MCP messages; no HTTP server is needed.
	transport := flag.String("transport", "stdio", "MCP transport: stdio or http")
	backendMode := flag.String("backend", "simulation", "Action backend: simulation or live (GitHub)")
	flag.Parse()
	// Validate flags before loading credentials or starting either transport.
	if *transport != "stdio" && *transport != "http" {
		log.Fatalf("unknown transport %q: use stdio or http", *transport)
	}
	var backend actionBackend
	switch *backendMode {
	case "simulation":
		backend = simulationBackend{}
	case "live":
		// MCP owns stdin/stdout, so credential setup must be done separately.
		if err := github.LoadGitHubToken(); err != nil {
			log.Fatal(err)
		}
		operations := controller.New()
		operations.ReportDiscoveryError = func(mailbox int, err error) {
			log.Printf("could not read mailbox %d: %q", mailbox, err.Error())
		}
		backend = &liveBackend{operations: operations}
	default:
		log.Fatalf("unknown backend %q: use simulation or live", *backendMode)
	}
	server := newServerWithBackend(backend)
	switch *transport {
	case "stdio":
		// stdout belongs to MCP; log writes diagnostics to stderr.
		if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatal(err)
		}
	case "http":
		// Optional alternative for HTTP clients: -transport=http.
		handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
			return server
		}, &mcp.StreamableHTTPOptions{JSONResponse: true})
		mux := http.NewServeMux()
		mux.Handle("/mcp", handler)
		log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
	default:
		log.Fatalf("unknown transport %q: use stdio or http", *transport)
	}
}
