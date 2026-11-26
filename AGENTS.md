# Repository Guidelines

## Project Structure

- `backend/services/auth/` contains the Go authentication service. Its entry point is `cmd/main.go`, and `internal/app/` assembles and starts the Gin server.
- Keep entities and repository interfaces in `internal/domain/`, business logic in `internal/usecase/`, and repository implementations in `internal/infrastructure/repository/`. HTTP routing, request and response types, and JWT handling live in `internal/transport/http/`.
- `backend/services/shared/pkg/` contains reusable cryptography, middleware, and utility packages. See `docs/Specifications.md` and `docs/backend/auth/` for requirements and auth design diagrams.

## Build, Test, and Run

Use Go 1.23.7 or newer and Make. Run these commands from the repository root.

- `make generate` generates the auth injector with the Wire version pinned in the auth Makefile. The generated `wire_gen.go` is ignored by Git.
- `make build` builds auth into `bin/auth`. `make run` starts it on port 8080 using the root `.env` or the process environment.
- `make test` runs tests in both Go modules. Build, run, and test generate the injector when needed.

The modules resolve locally without a Go workspace. CI sets `GOWORK=off` and runs generation, build, and tests. To inspect coverage locally, run `go test -cover ./...` in each module after generation.

Copy `.env.example` to `.env` and replace the placeholder with the output of `openssl rand -base64 32`. The key must encode at least 32 random bytes. Configure the listen address with `GOPH_KEEPER_HTTP_ADDR`, token lifetime with `GOPH_KEEPER_JWT_TTL`, and Gin mode with `GIN_MODE`. Values in the process environment override `.env`, which overrides the defaults. Set `GOPH_KEEPER_ENV_FILE` to use a different file. If starting the binary directly, the default file is `.env` in the working directory. Inject a stable key from secret storage for deployed instances.

## Coding Style

Run `gofmt -w` on changed Go files. Use tabs for indentation, short lowercase package names, and mixed-case Go identifiers. Follow existing descriptive filenames such as `create_user.go`. Keep service-specific Gin types in the HTTP transport layer.

## Testing

Use Go’s standard `testing` package. Place automated tests next to the code in `*_test.go` files and name test functions `TestXxx`. The specification requires at least 80% unit-test coverage across the system. For a manual auth check, start the service and send the requests in `backend/services/auth/test/` with matching, nonempty test credentials, registering before logging in. The in-memory repository resets on restart.

## Commits and Pull Requests

Use short, descriptive commit subjects. History commonly uses prefixes such as `feat:`, `test:`, and `doc:`. In pull requests, summarize the change, link related issues when available, and list verification commands or manual checks. Describe any API behavior changes with example requests when helpful.
