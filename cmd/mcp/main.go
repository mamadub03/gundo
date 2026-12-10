package main

import (
	// used to manage the lifecycle of the server and handle requests
	"context"
	"log"
	"net/http"
	"time"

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

// given the mcp handle signature requires an input param we can define an empty struct
//
//	to use as input for the GetTime function or any function that does not require input from the user.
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

func main() {
	//mcp.implementaton  meant to create an instance of a struct that is used duirng init phase
	//pointer var
	server := mcp.NewServer(&mcp.Implementation{Name: "greeter", Version: "v1.0.0"}, nil)

	// add the tool to the server
	mcp.AddTool(
		// server instance created above
		server,
		// tool metadata
		&mcp.Tool{
			Name:        "greet",
			Description: "say hi",
		},
		// function to call when the tool is invoked
		SayHello,
	)

	// time addition
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_time",
			Description: "get the current time",
		},
		GetTime,
	)

	// Run the server over stdin/stdout, until the client disconnects.
	// if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
	// 	log.Fatal(err)
	// }

	// create new HTTP handler for MCP
	// param1 = function that returns the server instance
	// param2 = options for the handler, in this case we want to return JSON responses
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{JSONResponse: true})

	// handle requests to the /mcp endpoint with the handler we just created
	http.Handle("/mcp", handler)
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))

}
