package main

import (
	"context"
	coursemcp "github.com/PaddyFrenchman/AI/integrations/mcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"log"
)

func main() {
	if err := coursemcp.NewServer().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
