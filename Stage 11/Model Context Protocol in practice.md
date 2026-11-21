# Model Context Protocol in Go

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 10](../Stage%2010/Stateful%20workflows%20and%20recovery%20in%20Go.md) | [Next: Stage 12](../Stage%2012/Frameworks%20and%20multi-agent%20patterns.md)


## Purpose and prerequisites

Stage 11 implements roadmap M11. Complete Stages 9-10. Allow 10-14 hours. Expose typed Go read tools through the official MCP Go SDK, discover them from a separate client, and connect the result to the workflow. The pinned module and tests are in [integrations/mcp](../integrations/mcp).

## Lesson 1 - Separate host, client, server and authority

The host application owns the user task, the client manages a protocol session, and the server exposes capabilities. Distinguish tools (operations), resources (addressable content) and prompts (reusable prompt material). Discovery describes capabilities; it does not grant permission to execute them.

Draw the identity path through host, MCP session, server and backend repository. Obtain tenant and actor through trusted authentication. A tool argument such as employee ID is a lookup target, not permission to read that employee. Keep read/action credentials and tools separate.

## Lesson 2 - Read the actual typed Go server

Use the module's committed `go.mod`/`go.sum` rather than fetching an unpinned library version while following the lesson. The server registers typed arguments and results with `mcp.AddTool`; local business validation still runs inside the handler.

```go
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
```

These are synthetic one-identity tools. They do not implement production tenant authentication. Replace their fixture data with Stage 5's scoped repository functions, and build verified caller identity from server/session authentication rather than from model-supplied arguments. No provider key is required for the local protocol tests.

## Lesson 3 - Discover and invoke over a real protocol session

Read the [client/server tests](../integrations/mcp/server_test.go). The in-memory transport test uses actual SDK sessions, discovery and `CallTool`; the stdio test starts a separate Go helper process and repeats discovery, successful search and delivered tool-error behavior. These are real protocol interactions with synthetic business data, not model-quality tests.

From the repository root:

```bash
cd integrations/mcp
go test -v ./...
go test -race ./...
go run ./cmd/server
```

The final command starts a stdio server awaiting an MCP host; ordinary terminal text is not a valid client. Use the tests or a documented host to drive it. Keep protocol traffic on stdout and diagnostics on stderr. The test's child process inherits a development environment for reproducibility; a deployed host should pass only the required environment/credentials to an external server.

Inspect `ListTools` results, input/output schemas and call results. Distinguish a delivered tool error (`IsError`) from a transport/session error returned as a Go `error`. Validate structured results and output size before including them in model context. The current fixtures test protocol/error mechanics, not every possible source permission or content shape.

## Lesson 4 - Remote transport and authentication

Use the official SDK's documented Streamable HTTP transport for a remote server. Verify the current SDK/protocol version and pin it. Stdio process identity and remote HTTP user identity are different security models; environment variables do not automatically become delegated remote-user credentials.

Add server-side token verification, intended audience/scope checks and backend data/action authorization. Test two tenants, an expired credential, wrong audience, missing scope and a request for another tenant's record. Discovery must not make an administrative tool usable by a read-only agent.

Do not forward arbitrary caller tokens to unrelated services. Check the official MCP HTTP authorization specification for the flow; verify that a client/host actually supports the required mechanism instead of assuming every MCP connection handles identity identically.

## Lesson 5 - Integrate without losing errors or budgets

Write a Go adapter from Stage 9's `Tool` interface to MCP calls. Preserve call IDs, typed arguments, context deadlines, error categories and source provenance. Keep a static allowed-capability policy when the server discovers new tools.

Retry only operations with appropriate semantics. A lost read observation can be retried within budget; a remote write requires idempotency and reconciliation just like Stage 10. The protocol does not eliminate uncertain execution.

Terminate the server during a call, change a result schema and return an oversized payload. Report which capability is unavailable without turning a network error into a claim that a business record does not exist.

## Guided project - A reusable Go tool server

1. Run in-memory and separate-process stdio discovery/call tests.
2. Replace synthetic tools with the scoped source/request repositories.
3. Connect Stage 9/10 through a typed MCP adapter and fixed capability policy.
4. Implement authenticated remote HTTP transport using the documented Go SDK APIs.
5. Verify malformed inputs, authorization failures, unavailable server and contract mismatch.
6. Trace host, server and backend calls with one propagated correlation ID.
7. Record SDK/protocol versions and a contract migration strategy.

Deliver Go server/client code, nonsecret host configuration, capability manifest, test fixtures and redacted traces. Keep remote authentication and real backend access pending until you have executed those exercises; the included stdio/in-memory tests do not prove them.

## Required architecture and backend integration review

Draw the actual host → client → server → backend trust boundaries and mark where identity, tool schemas, deadlines and audit IDs are established. Explain tools, resources and prompts separately from the model provider's tool-call format. Record the protocol/SDK versions used and the negotiated capabilities; do not assume discovery grants permission.

Connect one discovered Go MCP tool to the authenticated, tenant-scoped Stage 5 repository interface. Trace a complete model proposal → validated dispatch → MCP call → scoped backend read → typed result → final evidence path. Include remote authentication failure, tool-level failure, timeout and revoked access. Verify each is distinguishable from a successful empty business result. Keep transport credentials separate from backend authorization.

Use the local SDK/stdio tests as the starting point. Authenticated remote transport and actual host/backend integration require separate recorded evidence, including rejection of one out-of-scope request before any protected content reaches model context.

## Assessment and completion

Explain discovery versus permission, tool errors versus transport errors and the identity boundary around a caller-supplied ID. Answer: capabilities describe operations; trusted authorization permits a scoped call; delivery can succeed while the operation fails; lookup targets never establish caller authority.

- [ ] Demonstrate discovery, typed invocation and tool errors over Go sessions.
- [ ] Verify the separate-process stdio path.
- [ ] Enforce backend permission scope independently of model arguments.
- [ ] Complete authenticated remote transport and trace propagation.
- [ ] Record locked versions, error behavior and remaining limitations.

## Primary references

- [Official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [Go SDK client guide](https://github.com/modelcontextprotocol/go-sdk/blob/main/docs/client.md)
- [MCP HTTP authorization](https://modelcontextprotocol.io/specification/latest/basic/authorization)


## Practical example — Simple Banking

Expose authenticated banking read tools through the official Go MCP SDK. Follow [practical chapter 03](../Practical%20example/03-tools-and-mcp.md). Keep synthetic, specified and actual integrated behavior distinct; record the banking revision and observed results.


## Worked example and employer evidence

Follow Stage 11 in the [worked-example workbook](../Practical%20example/EXAMPLE-WORKBOOK.md): read the implementation and assertions, predict the result, run the commands, investigate the specified failure and retain the evidence. Apply the [example quality standard](../Practical%20example/EXAMPLE-STANDARD.md). Use the [integrated demonstration](../Practical%20example/EMPLOYER-DEMO.md) to explain how this mechanism contributes to Simple Banking; identify which behavior is supplied, which you implemented and which real integration remains unverified.
