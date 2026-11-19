package coursemcp

import (
	"context"
	"errors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"strings"
)

type SearchArgs struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}
type Document struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
type SearchResult struct {
	Documents []Document `json:"documents"`
}

func NewServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "course-read-tools", Version: "1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "search_documents", Description: "Search synthetic policy evidence"}, func(ctx context.Context, req *mcp.CallToolRequest, args SearchArgs) (*mcp.CallToolResult, SearchResult, error) {
		if strings.TrimSpace(args.Query) == "" || args.Limit < 1 || args.Limit > 5 {
			return nil, SearchResult{}, errors.New("invalid search arguments")
		}
		result := SearchResult{Documents: []Document{}}
		if strings.Contains(strings.ToLower(args.Query), "engineering") {
			result.Documents = append(result.Documents, Document{"policy-1", "Engineering access requires approval."})
		}
		return nil, result, nil
	})
	type RequestArgs struct {
		RequestID string `json:"request_id"`
	}
	type RequestResult struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "get_access_request", Description: "Read the single synthetic request"}, func(ctx context.Context, req *mcp.CallToolRequest, args RequestArgs) (*mcp.CallToolResult, RequestResult, error) {
		if args.RequestID != "request-1" {
			return nil, RequestResult{}, errors.New("no accessible request")
		}
		return nil, RequestResult{ID: args.RequestID, Status: "pending_approval"}, nil
	})
	return server
}
