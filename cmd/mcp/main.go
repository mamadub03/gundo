package main

import (
	// used to manage the lifecycle of the server and handle requests
	"context"
	"log"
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

func main() {
	// Create a server with a single tool.
	//mcp.implementaton  meant to create an instance of a struct that is used duirng init phase
	//pointer var
	server := mcp.NewServer(&mcp.Implementation{Name: "greeter", Version: "v1.0.0"}, nil)
	
	// add the tool to the server
	mcp.AddTool(
		// server instance created above
		server, 
		// tool metadata
		&mcp.Tool{
			Name: "greet",
			Description: "say hi",
		},
		// function to call when the tool is invoked
		SayHello,
	)
	// Run the server over stdin/stdout, until the client disconnects.
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
