# Go MCP Template

A minimal, production-ready **Go MCP server template** that deploys as a Vercel serverless function. It uses the official Model Context Protocol Go SDK, stateless Streamable HTTP, OAuth through a keymaster authorization server, and an optional bundled ZueDocs site.

**This is infrastructure, not a CLI.** There is no npm package, executable shim, release workflow, or version-tag pipeline. Vercel deploys the service from the `main` branch.

## Included

- `api/mcp.go`: minimal Vercel Go Function entrypoint.
- `pkg/server/server.go`: fail-closed keymaster OAuth (the `github.com/amxv/keymaster/resource` module) and stateless MCP Streamable HTTP.
- `pkg/server/tools.go`: two fully working sample tools, **`echo_text`** (text result) and **`add_numbers`** (structured JSON result).
- `pkg/server/server_test.go`: end-to-end HTTP JSON-RPC tests for authentication, initialization, tools/list, and tools/call.
- `docs/`: Astro + ZueDocs documentation workspace that can deploy independently to another Vercel project.
- `vercel.json`: production-friendly `/mcp` rewrite, Go Function settings, and `main` deployment routing.

## Start a new project

1. [Create a repository from this template](https://github.com/amxv/go-mcp-template/generate) and clone it.
2. Replace `github.com/amxv/go-mcp-template` in `go.mod` and `api/mcp.go` with your new module path.
3. Rename the MCP implementation in `pkg/server/tools.go` and replace the two sample handlers with your real tools.
4. Set up a Vercel project with the repository root as its Root Directory, Framework Preset **Other**, and Git auto-deployments on `main`.
5. Set `KEYMASTER_URL` (your keymaster, such as `https://api.keymaster.example.com`) and `MCP_RESOURCE_URL` (`https://your-api-domain.example/mcp`) in the Vercel **Production** environment. Nothing is registered in keymaster.
6. Connect ChatGPT or Claude to `https://your-api-domain.example/mcp` with **OAuth**, then approve it on keymaster with your passkey. The first connection is marked **New server**; approving it adds the server.

For a custom domain, attach it to Vercel and configure the DNS record Vercel provides. Keep DNS-only mode during ownership verification.

**Security:** The URL contains no secret. Every request needs a one-hour keymaster access token issued for this exact URL; the server fails closed when the keymaster settings are unset. Keep tools with a fixed list from advertising `tools.listChanged`, so subscription requests finish instead of holding a serverless function open until it times out.

## Development

Requirements: Go 1.26+ and Bun (only for the docs).

```sh
make check
make docs-install
make docs-check
make docs-build
```

The sample tools can be tested entirely offline. Handler tests use `keymaster.NewTestIssuer` to mint tokens without a keymaster deployment. Check a deployment with `go install github.com/amxv/keymaster/cmd/keymaster@latest` and `keymaster doctor https://your-api-domain.example/mcp`.

## Editing the MCP tool surface

Handlers use `mcp.AddTool` with typed inputs and optional typed outputs. Tools are defined in `pkg/server/tools.go`; the public entrypoint and authentication don't need to change.

Use **`echo_text`** for the unstructured text response example and **`add_numbers`** for the JSON schema/structured output example. Delete or rename these when adapting the template; don't ship irrelevant samples in a production service.

## Docs site

The docs app is self-contained under `docs/`. Link it to a **separate** Vercel project with Root Directory `docs`, Framework Preset Astro, and its own domain. It doesn't need MCP credentials and shouldn't receive them.

Documentation: [`docs/src/content/docs`](docs/src/content/docs) and [`docs/src/data/docs.ts`](docs/src/data/docs.ts).

Licensed under Apache-2.0.
