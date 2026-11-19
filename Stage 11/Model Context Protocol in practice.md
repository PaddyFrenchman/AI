# Model Context Protocol in practice

[Course index](../README.md) | [Roadmap](../AI-Roadmap.md) | [Previous: Stage 10](../Stage%2010/Stateful%20workflows%20and%20LangGraph.md) | [Next: Stage 12](../Stage%2012/Frameworks%20and%20multi-agent%20patterns.md)

## Purpose and prerequisites

Stage 11 implements roadmap M11. Complete Stage 9's tool contracts and Stage 10's workflow boundaries. Allow 10-14 hours. You will expose reusable read tools through an MCP server, discover them from a separate client and integrate them with your workflow.

MCP standardizes communication between clients and capability providers. It does not replace application authorization, validate the truth of source content or make arbitrary tools safe.

## Lesson 1 - Identify the participants and capabilities

The host is the application using capabilities, the client manages a protocol connection, and the server exposes capabilities. Distinguish tools, resources and prompts: a callable operation, addressable content and reusable prompt material have different purposes.

Discovery provides names, descriptions and schemas. The client still needs an allowlist and policy for which capabilities may be presented to a model and invoked. A newly discovered write tool must not automatically join a read-only assistant's permissions.

Draw a request trace from user identity through host, MCP client, server and underlying repository/database. At every boundary, specify the identity used and the data/action authorization check.

## Lesson 2 - Choose a reproducible SDK track

The supplied syllabus names FastMCP. This lab deliberately uses the official Python SDK's **v1 FastMCP API**, installed with `mcp>=1.20,<2`, and then locks the resolved version. The current SDK documentation also describes a v2 migration with changed APIs. Do not mix v2 `MCPServer` examples, standalone `fastmcp` package examples and these v1 imports without an explicit migration.

Install in a stage-local environment and record the version. Read the official v1 server/client documentation for this lab; use the migration guide for a later v2 port. A version constraint is a compatibility choice, not a claim that v1 is the latest release.

## Lesson 3 - Build a local FastMCP server

Save as `mcp_server.py`. These are fixed synthetic records scoped to one local lab identity. There is no multiuser authentication in this initial stdio example.

```python
from mcp.server.fastmcp import FastMCP

server = FastMCP("AI course read tools")
DOCUMENTS = [
    {"id": "policy-1", "text": "Engineering access requires approval."},
    {"id": "garden-1", "text": "Garden watering is scheduled weekly."},
]

@server.tool()
def search_documents(query: str, limit: int = 3) -> list[dict[str, str]]:
    """Search synthetic policy records; returns IDs and source text."""
    if not query.strip() or len(query) > 200 or not 1 <= limit <= 5:
        raise ValueError("Invalid query or result limit")
    words = set(query.lower().split())
    return [doc.copy() for doc in DOCUMENTS
            if words & set(doc["text"].lower().split())][:limit]

@server.tool()
def get_access_request(request_id: str) -> dict[str, str]:
    """Read the single synthetic access request allowed in this lab."""
    if request_id != "request-1":
        raise ValueError("No accessible request")
    return {"id": request_id, "status": "pending_approval"}

if __name__ == "__main__":
    server.run(transport="stdio")
```

The server must keep protocol traffic on stdout and diagnostic logs on stderr. A stray `print` to stdout can corrupt a stdio session. For real tools, preserve Stage 9's argument, path, result-size and authorization checks inside the server implementation.

## Lesson 4 - Discover and invoke from a separate client

Save beside the server as `mcp_client.py`:

```python
import asyncio
import os
import sys
from pathlib import Path
from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client

async def main():
    params = StdioServerParameters(
        command=sys.executable,
        args=[str(Path(__file__).with_name("mcp_server.py"))],
        env={"PATH": os.environ.get("PATH", ""),
             "PYTHONPATH": os.environ.get("PYTHONPATH", "")},
    )
    async with stdio_client(params) as (read, write):
        async with ClientSession(read, write) as session:
            await session.initialize()
            discovered = await session.list_tools()
            assert "search_documents" in {tool.name for tool in discovered.tools}
            result = await session.call_tool("search_documents",
                {"query": "Engineering", "limit": 2})
            assert not result.isError
            assert any(item.type == "text" and "policy-1" in item.text
                       for item in result.content)
            denied = await session.call_tool("get_access_request",
                                             {"request_id": "unknown"})
            assert denied.isError
    print("Discovery, invocation and tool-error checks passed")

if __name__ == "__main__":
    asyncio.run(main())
```

Run `python mcp_client.py`. It starts a server process, initializes the connection, lists capabilities and invokes two tools. The child environment deliberately omits provider credentials; pass only required secrets through a deliberate server configuration when adding real integrations.

Distinguish a successfully delivered tool error from a broken connection. Both need handling, but only the latter prevents protocol exchange. Return bounded, schema-checked observations to the agent rather than blindly concatenating all server output.

## Lesson 5 - Transport and identity boundaries

Stdio is useful for a local child process. A remote HTTP transport introduces network timeouts, server identity, authentication and token audience/scope questions. Use the currently supported transport/authentication flow for your chosen SDK and protocol version; do not assume a local stdio environment variable becomes a remote user identity.

For HTTP, configure identity verification at the server, reject tokens not intended for it, and map the authenticated caller to backend permissions. Avoid passing arbitrary tokens onward to unrelated services. Resource authorization still applies even after transport authentication succeeds.

**Lab:** expose the two synthetic tools through a documented remote transport in your chosen SDK track. Add authenticated identities for two tenants. Verify expired credentials, wrong audience, missing scope and cross-tenant record requests. Do not expose an unauthenticated development server publicly.

## Lesson 6 - Integration, retries and contracts

Attach the server to Stage 10 through a small client adapter. Pin allowed tool names and validate returned fields before enriching context. Include protocol/server/tool versions in diagnostic metadata. Test how the host behaves if a tool is renamed or its output contract changes.

Retry discovery and read operations only within a bounded policy. A write-capable MCP tool would need idempotency and reconciliation, just like any other remote action. The protocol does not erase distributed-system uncertainty.

**Failure drill:** terminate the server during a call, return malformed tool content, exceed output limits and remove a discovered capability. The assistant must report the specific blocked capability without claiming that the business record is absent.

## Guided project and evidence

1. Run the separate-process stdio example and inspect discovered schemas.
2. Replace synthetic data with the Stage 5 repository functions under server-side permissions.
3. Keep a fixed allowlist when connecting Stage 9/10 to the server.
4. Complete the authenticated remote-transport lab.
5. Test malformed arguments, unauthorized identities, expired credentials, unavailable server and contract mismatch.
6. Trace client, server and backend access with one correlation ID.
7. Write a migration note comparing this FastMCP compatibility track with the documented v2 APIs.

Deliver server/client code, environment configuration without secrets, allowed-capability manifest, contract fixtures and failure traces. Keep local stdio success separate from remote authentication completion in your checklist.

## Assessment and completion

Explain discovery versus permission, tool errors versus transport errors, and why a caller-supplied employee ID is not authorization. **Answer guide:** discovery describes capability; authorization grants a scoped operation; delivery can succeed with a tool-level failure; identity and entitlements must be checked by trusted server code.

- [ ] Demonstrate real client/server discovery and typed invocation.
- [ ] Preserve permissions when a second client connects.
- [ ] Complete remote authentication tests or record the specific pending integration.
- [ ] Distinguish contract, tool and transport failures.
- [ ] Document SDK track, locked version and migration implications.

## Primary references

- [Official Python SDK v1 documentation](https://py.sdk.modelcontextprotocol.io/v1/)
- [v1 client documentation](https://py.sdk.modelcontextprotocol.io/v1/client/)
- [Official v1-to-v2 migration guide](https://py.sdk.modelcontextprotocol.io/migration/)
- [MCP HTTP authorization specification](https://modelcontextprotocol.io/specification/latest/basic/authorization)

## Working directory and verification boundary

Create `Stage 11/lab/` for your implementation, fixtures and a stage-local Python environment. Save each runnable block using the filename named above and execute it from that directory. Install only the dependencies required by that lab and record the resolved versions. Follow the [course index](../README.md) for environment, evidence and progression conventions.

The [authoring validation report](../VALIDATION.md) distinguishes examples executed during preparation from syntax checks and learner-run integrations. Its results are not evidence that you have completed this stage. Leave checklist items pending until your own artifacts demonstrate them.
