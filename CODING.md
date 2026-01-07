# CODING.md

Guidelines for coding agents working on this package.

## Quick Reference

```bash
go build ./...          # Build
go test ./...           # Run all tests
go test -run TestName   # Run single test
go vet ./...            # Static analysis
```

## Package Structure

```
prng/
├── prng.go          # Main implementation: New(), Source, Rand
├── prng_test.go     # Unit tests
├── README.md        # User documentation
├── LICENSE          # MIT license
└── AGENTS.md        # Agent instructions
```

## Core Types

### Source (interface)
Defines requirements for a serializable random source. Satisfied by:
- `*rand.ChaCha8` from `math/rand/v2`
- `*rand.PCG` from `math/rand/v2`

Methods:
- `Uint64() uint64` — core random generation
- `MarshalBinary() ([]byte, error)` — serialize state
- `UnmarshalBinary([]byte) error` — restore state
- `AppendBinary([]byte) ([]byte, error)` — append state to slice
- `Read([]byte) (int, error)` — fill buffer with random bytes
- `Seed([32]byte)` — reinitialize with seed

### Rand (struct)
Wraps a Source to provide:
1. All `rand.Rand` methods (Int, Float64, Perm, Shuffle, etc.)
2. State serialization via embedded Source methods

Internal fields:
- `src Source` — the underlying source for state operations
- `r *rand.Rand` — stdlib Rand for number generation

## Design Decisions

1. **Delegation pattern**: Random methods delegate to `r.r`, state methods delegate to `r.src`
2. **Interface satisfaction**: `Rand` satisfies `rand.Source` (compile-time check in prng.go)
3. **No external deps**: stdlib only, keeps the package minimal

## Code Conventions

- **Formatting**: Use `gofmt`
- **Documentation**: All exported types/functions have doc comments
- **Error handling**: Return errors, never panic in production code
- **Testing**: Table-driven tests, subtests for method groups
- **Naming**: 
  - Exported: `CamelCase`
  - Unexported: `camelCase`
  - Receivers: single letter (`r` for Rand)

## Adding New Methods

When adding methods to Rand:
1. If it's a random generation method → delegate to `r.r`
2. If it's a state/serialization method → delegate to `r.src`
3. Add doc comment describing behavior
4. Add corresponding test in prng_test.go

## Testing Guidelines

- Test all public methods
- Verify determinism: same seed → same sequence
- Test state round-trip: Marshal → Unmarshal → same values
- Use subtests for related methods
