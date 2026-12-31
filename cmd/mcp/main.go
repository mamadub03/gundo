package main

import (
	"context"
	"log"

	"gundo/shared"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	if err := shared.InitializeGitHubToken(); err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "gundo-live",
		Version: "v0.2.0",
	}, nil)
	registerGundoTools(server)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
