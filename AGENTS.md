# AGENTS.md

## Build & Test Commands
- Build: `go build ./...`
- Test all: `go test ./...`
- Test single: `go test -run TestName ./...`
- Vet: `go vet ./...`

## Architecture
Small Go library wrapping `math/rand/v2` Sources (ChaCha8, PCG) to provide both
`rand.Rand` functionality and state serialization (MarshalBinary/UnmarshalBinary).
- Single package: `github.com/mdhender/prng`
- Main types: `Source` interface, `Rand` struct wrapper

## Code Style
- Follow standard Go conventions (gofmt, go vet)
- No external dependencies—stdlib only
- Use named return values sparingly
- Error handling: return errors, don't panic (except unimplemented stubs)
- Imports: stdlib only, group with blank line if adding external deps later
- Naming: CamelCase for exported, camelCase for unexported
