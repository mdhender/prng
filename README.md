# prng

A Go library that wraps `math/rand/v2` Sources (e.g. ChaCha8, PCG) to provide both `rand.Rand` functionality and state serialization via `MarshalBinary`/`UnmarshalBinary`.

> ⚠️ This package is **not** suitable for cryptographic use.
> For security-sensitive applications, use `crypto/rand` instead.

Features:
- **Rand**: Single-threaded PRNG (no mutex overhead)
- **ConcurrentRand**: Thread-safe PRNG with mutex protection
- **Generator**: Common interface for both types

## Requirements

- Go 1.23 or later

## Installation

```bash
go get github.com/mdhender/prng
```

## Usage

### Basic Usage

```go
package main

import (
    "math/rand/v2"

    "github.com/mdhender/prng"
)

func main() {
    // Create a new PRNG using ChaCha8
    src := rand.NewChaCha8([32]byte{1, 2, 3}) // seed with 32 bytes
    rng := prng.New(src)

    // Use like standard rand.Rand
    n := rng.IntN(100)
    f := rng.Float64()
    perm := rng.Perm(10)
}
```

### Concurrent Usage

```go
package main

import (
    "math/rand/v2"
    "sync"

    "github.com/mdhender/prng"
)

func main() {
    src := rand.NewChaCha8([32]byte{1, 2, 3})
    rng := prng.NewConcurrent(src) // safe for concurrent use

    var wg sync.WaitGroup
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            _ = rng.IntN(100)
        }()
    }
    wg.Wait()
}
```

### Determinism and Concurrency

`ConcurrentRand` ensures that concurrent access from multiple goroutines is race-free and that the internal state remains consistent.

However, the **order of random draws** still depends on goroutine scheduling. If the relative timing of calls changes between runs, the sequence of random values will also change.

For fully reproducible simulations, prefer:
- A single goroutine driving the PRNG, or
- Independent PRNG instances (with known seeds) per goroutine, and deterministic coordination.

### Creating Child Generators

The `Child()` method creates an independent PRNG seeded from the parent's current state. This is useful for:
- Giving each subsystem or goroutine its own deterministic stream
- Creating reproducible sub-simulations without affecting the parent sequence

```go
package main

import (
    "fmt"
    "math/rand/v2"

    "github.com/mdhender/prng"
)

func main() {
    src := rand.NewPCG(12345, 67891)
    rng := prng.New(src)

    // Create independent child generators
    physics := rng.Child()
    ai := rng.Child()

    // Each child has its own deterministic sequence
    fmt.Println("Physics:", physics.Float64())
    fmt.Println("AI:", ai.IntN(100))

    // Parent continues with its own sequence
    fmt.Println("Parent:", rng.IntN(1000))
}
```

Key properties of `Child()`:
- **Deterministic**: Same parent state always produces the same child sequence
- **Independent**: Children do not share state with parent or siblings
- **Consumes parent state**: Each `Child()` call advances the parent's state, so successive children differ

For concurrent use, `ConcurrentRand.Child()` returns a `*ConcurrentRand`:

```go
src := rand.NewPCG(12345, 67891)
rng := prng.NewConcurrent(src)

// Safe to call from multiple goroutines
child := rng.Child() // returns *ConcurrentRand
```

### Using the Generator Interface

```go
package main

import (
    "fmt"
    "math/rand/v2"

    "github.com/mdhender/prng"
)

func rollDice(g prng.Generator) int {
    return g.IntN(6) + 1
}

func main() {
    src := rand.NewChaCha8([32]byte{1, 2, 3})

    // Works with either type
    rng := prng.New(src)
    fmt.Println(rollDice(rng))

    src2 := rand.NewChaCha8([32]byte{4, 5, 6})
    crng := prng.NewConcurrent(src2)
    fmt.Println(rollDice(crng))
}
```

### Saving and Restoring State

```go
package main

import (
    "fmt"
    "math/rand/v2"

    "github.com/mdhender/prng"
)

func main() {
    src := rand.NewChaCha8([32]byte{1, 2, 3})
    rng := prng.New(src)

    // Generate some values
    fmt.Println(rng.IntN(100))
    fmt.Println(rng.IntN(100))

    // Save state
    state, err := rng.MarshalBinary()
    if err != nil {
        panic(err)
    }

    // Generate more values
    fmt.Println(rng.IntN(100))
    fmt.Println(rng.IntN(100))

    // Restore state
    if err := rng.UnmarshalBinary(state); err != nil {
        panic(err)
    }

    // These will produce the same values as before restore
    fmt.Println(rng.IntN(100)) // same as first post-save value
    fmt.Println(rng.IntN(100)) // same as second post-save value
}
```

### Compatibility of Serialized State

This library forwards `MarshalBinary` / `UnmarshalBinary` to the underlying `math/rand/v2` source (e.g. `*rand.ChaCha8`).

As a result:
- The binary state format is determined by the Go standard library implementation.
- There is **no guarantee** that serialized state will remain compatible across different Go versions or when changing the underlying source type.

If you need long-term, cross-version compatibility for saved games or simulations, you should:
- Pin your Go toolchain version, or
- Implement a custom `Source` with a stable, documented binary format.

### Saving and Restoring State with SQLite3

```go
package main

import (
    "database/sql"
    "fmt"
    "log"
    "math/rand/v2"

    "github.com/mdhender/prng"
    _ "github.com/mattn/go-sqlite3"
)

func main() {
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Create table to store PRNG state
    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS prng_state (
            id INTEGER PRIMARY KEY,
            name TEXT UNIQUE NOT NULL,
            state BLOB NOT NULL
        )
    `)
    if err != nil {
        log.Fatal(err)
    }

    // Create and use a PRNG
    src := rand.NewChaCha8([32]byte{1, 2, 3})
    rng := prng.New(src)

    fmt.Println("Initial values:")
    fmt.Println(rng.IntN(100))
    fmt.Println(rng.IntN(100))

    // Save state to database
    if err := saveState(db, "game_rng", rng); err != nil {
        log.Fatal(err)
    }
    fmt.Println("State saved")

    // Generate more values
    fmt.Println("After save:")
    val1 := rng.IntN(100)
    val2 := rng.IntN(100)
    fmt.Println(val1)
    fmt.Println(val2)

    // Restore state from database
    if err := restoreState(db, "game_rng", rng); err != nil {
        log.Fatal(err)
    }
    fmt.Println("State restored")

    // These will match the post-save values
    fmt.Println("After restore:")
    fmt.Println(rng.IntN(100)) // equals val1
    fmt.Println(rng.IntN(100)) // equals val2
}

func saveState(db *sql.DB, name string, rng *prng.Rand) error {
    state, err := rng.MarshalBinary()
    if err != nil {
        return err
    }
    _, err = db.Exec(`
        INSERT INTO prng_state (name, state) VALUES (?, ?)
        ON CONFLICT(name) DO UPDATE SET state = excluded.state
    `, name, state)
    return err
}

func restoreState(db *sql.DB, name string, rng *prng.Rand) error {
    var state []byte
    err := db.QueryRow(`SELECT state FROM prng_state WHERE name = ?`, name).Scan(&state)
    if err != nil {
        return err
    }
    return rng.UnmarshalBinary(state)
}
```

## Source Interface

The `Source` interface defines a serializable random source:

```go
type Source interface {
    Uint64() uint64
    AppendBinary(b []byte) ([]byte, error)
    MarshalBinary() ([]byte, error)
    UnmarshalBinary(data []byte) error
}
```

Both `*rand.ChaCha8` and `*rand.PCG` from `math/rand/v2` satisfy this interface.

## Generator Interface

The `Generator` interface is satisfied by both `*Rand` and `*ConcurrentRand`:

```go
type Generator interface {
    // Random number generation
    ExpFloat64() float64
    Float32() float32
    Float64() float64
    Int() int
    Int32() int32
    Int32N(n int32) int32
    Int64() int64
    Int64N(n int64) int64
    IntN(n int) int
    NormFloat64() float64
    Perm(n int) []int
    Shuffle(n int, swap func(i, j int))
    Uint() uint
    Uint32() uint32
    Uint32N(n uint32) uint32
    Uint64() uint64
    Uint64N(n uint64) uint64
    UintN(n uint) uint

    // Read fills p with random bytes
    Read(p []byte) (n int, err error)

    // State serialization
    AppendBinary(b []byte) ([]byte, error)
    MarshalBinary() ([]byte, error)
    UnmarshalBinary(data []byte) error
}
```

## License

MIT
