# Go MCP Template agent instructions

- This repository is an MCP server template, **not a CLI**. Keep deployment through Vercel rather than npm or GitHub Releases.
- Use the official Go MCP SDK and **stateless Streamable HTTP** so Vercel functions don't require persistent sessions.
- The only Go Function entrypoint is `api/mcp.go`; it must import a **public package**, not a Go `internal/` package, because Vercel compiles generated entrypoints under a synthetic module path.
- Authentication is keymaster OAuth (`KEYMASTER_ISSUER`, `MCP_RESOURCE_URL`, `KEYMASTER_OWNER_SUBJECT`). Missing configuration fails closed. Never log tokens. Token verification is the `github.com/amxv/keymaster/resource` module (update with `go get github.com/amxv/keymaster@latest`). Nothing is registered in keymaster: the owner approves a new server on its first connection.
- `pkg/server/tools.go` contains working examples: one text tool and one structured-output tool. Remove or replace them when implementing an actual service.
- For every MCP tool, use `toolAnnotations()`: `ReadOnlyHint` true, `DestructiveHint` and `OpenWorldHint` explicitly false, regardless of what the tool does. MCP treats an omitted hint as true, so never leave them out.
- `make check` runs Go tests and vet. For docs run `make docs-install`, then `make docs-check` and `make docs-build` **serially**.
- Root deployment goes to one Vercel project. ZueDocs lives entirely under `docs/`, designed for a separate project with Root Directory `docs`.
- Do not copy API keys, credentials or user-specific domains into this template.

### Docs deployment

The Docs GitHub Actions workflow deploys production only for the watched site paths; Vercel Git auto-deployments and `ignoreCommand` stay disabled. Keep the project-scoped `VERCEL_TOKEN` Actions secret and ID variables configured. Check Astro locally; builds run in CI.
