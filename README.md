# prng

A Go library that wraps `math/rand/v2` Sources (ChaCha8, PCG) to provide both `rand.Rand` functionality and state serialization via `MarshalBinary`/`UnmarshalBinary`.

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

The `Source` interface extends `rand.Source` with serialization methods:

```go
type Source interface {
    AppendBinary(b []byte) ([]byte, error)
    MarshalBinary() ([]byte, error)
    Read(p []byte) (n int, err error)
    Seed(seed [32]byte)
    Uint64() uint64
    UnmarshalBinary(data []byte) error
}
```

Both `*rand.ChaCha8` and `*rand.PCG` from `math/rand/v2` satisfy this interface.

## License

MIT
