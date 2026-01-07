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
├── prng.go          # Main implementation: New(), NewConcurrent(), Source, Rand, ConcurrentRand, Generator
├── prng_test.go     # Unit tests (external: package prng_test)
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

### Generator (interface)
Common interface for both Rand and ConcurrentRand. Includes all random generation methods plus state serialization.

**Stability note**: The `Generator` interface should be treated as stable post-v1. Avoid adding methods to `Generator`; introduce a new interface (e.g., `GeneratorEx`) instead if additional behavior is needed.

### Rand (struct)
Single-threaded PRNG wrapper (no mutex overhead). Wraps a Source to provide:
1. All `rand.Rand` methods (Int, Float64, Perm, Shuffle, etc.)
2. State serialization via Source methods
3. `Read([]byte) (int, error)` for filling buffers with random bytes

Internal fields:
- `src Source` — the underlying source for state operations
- `r *rand.Rand` — stdlib Rand for number generation

### ConcurrentRand (struct)
Thread-safe PRNG with mutex protection. Wraps a Rand with sync.Mutex.

Internal fields:
- `mu sync.Mutex` — protects all operations
- `r *Rand` — the underlying Rand

## Design Decisions

1. **Delegation pattern**: Random methods delegate to `r.r`, state methods delegate to `r.src`
2. **Interface satisfaction**: Both `*Rand` and `*ConcurrentRand` satisfy `rand.Source` and `Generator`
3. **No external deps**: stdlib only, keeps the package minimal
4. **External tests**: Tests use `package prng_test` to verify public API sufficiency

## Code Conventions

- **Formatting**: Use `gofmt`
- **Documentation**: All exported types/functions have doc comments
- **Error handling**: Return errors, never panic in production code
- **Testing**: Table-driven tests, subtests for method groups
- **Naming**: 
  - Exported: `CamelCase`
  - Unexported: `camelCase`
  - Receivers: single letter (`r` for Rand, `cr` for ConcurrentRand)

## Adding New Methods

When adding methods to Rand:
1. If it's a random generation method → delegate to `r.r`
2. If it's a state/serialization method → delegate to `r.src`
3. Add doc comment describing behavior
4. Add corresponding test in prng_test.go
5. Add matching method to ConcurrentRand (with mutex protection)
6. Add method to Generator interface if appropriate

## Testing Guidelines

- Test all public methods
- Verify determinism: same seed → same sequence
- Test state round-trip: Marshal → Unmarshal → same values
- Use subtests for related methods
- Test concurrent access with race detector (`go test -race`)
