package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	var instructions string
	content, err := os.ReadFile("AGENTS.md")
	if err != nil {
		log.Printf("Warning: could not read AGENTS.md: %v", err)
	} else {
		instructions = fmt.Sprintf("=== AGENTS.md ===\n%s\n=== AGENTS.md ===", string(content))
	}

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "agents-mcp",
			Version: "v0.1.0",
		},
		&mcp.ServerOptions{
			Instructions: instructions,
		},
	)

	if err := server.Run(context.Background(), mcp.NewStdioTransport()); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
