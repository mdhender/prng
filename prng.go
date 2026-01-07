// Package prng implements a wrapper around Go's math/rand/v2 Sources
// (ChaCha8, PCG, etc) to provide both rand.Rand functionality and state
// serialization via MarshalBinary/UnmarshalBinary.
//
// Two generator types are provided:
//   - Rand: single-threaded, no mutex overhead (typical use case)
//   - ConcurrentRand: thread-safe with mutex protection
//
// Both types satisfy the Generator interface for interchangeable use.
//
// This package is not intended for cryptographic use. For security-sensitive
// applications, use crypto/rand instead.
//
// Both *Rand and *ConcurrentRand implement encoding.BinaryMarshaler,
// encoding.BinaryUnmarshaler, io.Reader, and rand.Source.
package prng

import (
	"math/rand/v2"
	"sync"
)

// Generator is the interface for a random number generator with state serialization.
// Both Rand and ConcurrentRand satisfy this interface.
type Generator interface {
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
	// Read reads random bytes into a slice.
	Read(p []byte) (n int, err error)
	// state saving and restoring functions.
	AppendBinary(b []byte) ([]byte, error)
	MarshalBinary() ([]byte, error)
	UnmarshalBinary(data []byte) error
}

// New returns a new Rand that uses the given Source to generate random values.
func New(src Source) *Rand {
	return &Rand{
		src: src,
		r:   rand.New(src),
	}
}

// NewConcurrent returns a new ConcurrentRand that is safe for concurrent use.
func NewConcurrent(src Source) *ConcurrentRand {
	return &ConcurrentRand{
		r: New(src),
	}
}

// Source is the interface for a serializable random number source.
// It is satisfied by *rand.ChaCha8 and *rand.PCG from math/rand/v2.
type Source interface {
	// Uint64 satisfies the rand.Source64 interface.
	Uint64() uint64
	// State saving and restoring functions.
	AppendBinary(b []byte) ([]byte, error)
	MarshalBinary() ([]byte, error)
	UnmarshalBinary(data []byte) error
}

// Rand wraps a Source to provide random number generation with state serialization.
// It provides the same methods as rand.Rand plus methods to save and restore state.
type Rand struct {
	src Source
	r   *rand.Rand
}

// Child returns a new Rand that uses a seed derived from the current state.
// It changes the state of the original Rand so that subsequent calls to Child
// will return different generators.
func (r *Rand) Child() *Rand {
	mix := func(state uint64) uint64 {
		state += 0x9e3779b97f4a7c15
		z := state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		return z ^ (z >> 31)
	}

	// This function MUST consume exactly two Uint64 values from rng, in this order.
	seed := r.r.Uint64()
	seq := r.r.Uint64()

	seed = mix(seed)
	seq = mix(seq)

	// seq MUST be odd for PCG stream selection (see PCG 64/64)
	seq |= 1

	return New(rand.NewPCG(seed, seq))
}

// ExpFloat64 returns an exponentially distributed float64 in the range (0, +math.MaxFloat64].
func (r *Rand) ExpFloat64() float64 { return r.r.ExpFloat64() }

// Float32 returns a pseudo-random float32 in the half-open interval [0.0, 1.0).
func (r *Rand) Float32() float32 { return r.r.Float32() }

// Float64 returns a pseudo-random float64 in the half-open interval [0.0, 1.0).
func (r *Rand) Float64() float64 { return r.r.Float64() }

// Int returns a non-negative pseudo-random int.
func (r *Rand) Int() int { return r.r.Int() }

// Int32 returns a non-negative pseudo-random int32.
func (r *Rand) Int32() int32 { return r.r.Int32() }

// Int32N returns a pseudo-random int32 in the half-open interval [0, n).
func (r *Rand) Int32N(n int32) int32 { return r.r.Int32N(n) }

// Int64 returns a non-negative pseudo-random int64.
func (r *Rand) Int64() int64 { return r.r.Int64() }

// Int64N returns a pseudo-random int64 in the half-open interval [0, n).
func (r *Rand) Int64N(n int64) int64 { return r.r.Int64N(n) }

// IntN returns a pseudo-random int in the half-open interval [0, n).
func (r *Rand) IntN(n int) int { return r.r.IntN(n) }

// NormFloat64 returns a normally distributed float64 with mean 0 and stddev 1.
func (r *Rand) NormFloat64() float64 { return r.r.NormFloat64() }

// Perm returns a pseudo-random permutation of the integers [0, n).
func (r *Rand) Perm(n int) []int { return r.r.Perm(n) }

// Shuffle pseudo-randomizes the order of elements using the provided swap function.
func (r *Rand) Shuffle(n int, swap func(i, j int)) { r.r.Shuffle(n, swap) }

// Uint returns a pseudo-random uint.
func (r *Rand) Uint() uint { return r.r.Uint() }

// Uint32 returns a pseudo-random uint32.
func (r *Rand) Uint32() uint32 { return r.r.Uint32() }

// Uint32N returns a pseudo-random uint32 in the half-open interval [0, n).
func (r *Rand) Uint32N(n uint32) uint32 { return r.r.Uint32N(n) }

// Uint64 returns a pseudo-random uint64.
func (r *Rand) Uint64() uint64 { return r.r.Uint64() }

// Uint64N returns a pseudo-random uint64 in the half-open interval [0, n).
func (r *Rand) Uint64N(n uint64) uint64 { return r.r.Uint64N(n) }

// UintN returns a pseudo-random uint in the half-open interval [0, n).
func (r *Rand) UintN(n uint) uint { return r.r.UintN(n) }

// AppendBinary appends the binary representation of the source state to b.
func (r *Rand) AppendBinary(b []byte) ([]byte, error) { return r.src.AppendBinary(b) }

// MarshalBinary returns the binary representation of the source state.
func (r *Rand) MarshalBinary() ([]byte, error) { return r.src.MarshalBinary() }

// Read fills p with random bytes.
// It always returns len(p) and a nil error.
func (r *Rand) Read(p []byte) (n int, err error) {
	n = len(p)
	for len(p) >= 8 {
		v := r.src.Uint64()
		p[0] = byte(v)
		p[1] = byte(v >> 8)
		p[2] = byte(v >> 16)
		p[3] = byte(v >> 24)
		p[4] = byte(v >> 32)
		p[5] = byte(v >> 40)
		p[6] = byte(v >> 48)
		p[7] = byte(v >> 56)
		p = p[8:]
	}
	if len(p) > 0 {
		v := r.src.Uint64()
		for i := range p {
			p[i] = byte(v >> (8 * i))
		}
	}
	return n, nil
}

// UnmarshalBinary restores the source state from data.
func (r *Rand) UnmarshalBinary(data []byte) error { return r.src.UnmarshalBinary(data) }

// ConcurrentRand wraps a Rand with a mutex for safe concurrent use.
// All methods acquire the lock before delegating to the underlying Rand.
type ConcurrentRand struct {
	mu sync.Mutex
	r  *Rand
}

// Child returns a new ConcurrentRand that uses a seed derived from the current state.
// It changes the state of the original ConcurrentRand so that subsequent calls to Child
// will return different generators.
func (cr *ConcurrentRand) Child() *ConcurrentRand {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return &ConcurrentRand{r: cr.r.Child()}
}

func (cr *ConcurrentRand) ExpFloat64() float64 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.ExpFloat64()
}

func (cr *ConcurrentRand) Float32() float32 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Float32()
}

func (cr *ConcurrentRand) Float64() float64 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Float64()
}

func (cr *ConcurrentRand) Int() int {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Int()
}

func (cr *ConcurrentRand) Int32() int32 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Int32()
}

func (cr *ConcurrentRand) Int32N(n int32) int32 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Int32N(n)
}

func (cr *ConcurrentRand) Int64() int64 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Int64()
}

func (cr *ConcurrentRand) Int64N(n int64) int64 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Int64N(n)
}

func (cr *ConcurrentRand) IntN(n int) int {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.IntN(n)
}

func (cr *ConcurrentRand) NormFloat64() float64 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.NormFloat64()
}

func (cr *ConcurrentRand) Perm(n int) []int {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Perm(n)
}

func (cr *ConcurrentRand) Shuffle(n int, swap func(i, j int)) {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	cr.r.Shuffle(n, swap)
}

func (cr *ConcurrentRand) Uint() uint {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Uint()
}

func (cr *ConcurrentRand) Uint32() uint32 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Uint32()
}

func (cr *ConcurrentRand) Uint32N(n uint32) uint32 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Uint32N(n)
}

func (cr *ConcurrentRand) Uint64() uint64 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Uint64()
}

func (cr *ConcurrentRand) Uint64N(n uint64) uint64 {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Uint64N(n)
}

func (cr *ConcurrentRand) UintN(n uint) uint {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.UintN(n)
}

func (cr *ConcurrentRand) AppendBinary(b []byte) ([]byte, error) {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.AppendBinary(b)
}

func (cr *ConcurrentRand) MarshalBinary() ([]byte, error) {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.MarshalBinary()
}

func (cr *ConcurrentRand) Read(p []byte) (n int, err error) {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.Read(p)
}

func (cr *ConcurrentRand) UnmarshalBinary(data []byte) error {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	return cr.r.UnmarshalBinary(data)
}

// Compile-time interface satisfaction checks.
var (
	_ rand.Source = (*Rand)(nil)
	_ rand.Source = (*ConcurrentRand)(nil)
	_ Generator   = (*Rand)(nil)
	_ Generator   = (*ConcurrentRand)(nil)
	_ Source      = (*rand.ChaCha8)(nil)
	_ Source      = (*rand.PCG)(nil)
)
