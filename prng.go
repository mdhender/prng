// Package prng implements a wrapper around Go's math/rand/v2 Sources
// (ChaCha8, PCG, etc) so that we can easily get Rand's functionality
// plus the state-saving features of the Source.
package prng

import (
	"math/rand/v2"
)

// New returns a new Rand that uses the given Source to generate random values.
func New(src Source) *Rand {
	return &Rand{
		src: src,
		r:   rand.New(src),
	}
}

// Source is the interface that wraps the methods required for a serializable
// random number source. It extends rand.Source with state serialization methods.
type Source interface {
	AppendBinary(b []byte) ([]byte, error)
	MarshalBinary() ([]byte, error)
	Read(p []byte) (n int, err error)
	Seed(seed [32]byte)
	Uint64() uint64
	UnmarshalBinary(data []byte) error
}

// Rand wraps a Source to provide random number generation with state serialization.
// It provides the same methods as rand.Rand plus methods to save and restore state.
type Rand struct {
	src Source
	r   *rand.Rand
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
func (r *Rand) Read(p []byte) (n int, err error) { return r.src.Read(p) }

// Seed reinitializes the source with the provided seed.
func (r *Rand) Seed(seed [32]byte) { r.src.Seed(seed) }

// UnmarshalBinary restores the source state from data.
func (r *Rand) UnmarshalBinary(data []byte) error { return r.src.UnmarshalBinary(data) }

// compile time check that we satisfy the rand.Source interface
var _ rand.Source = (*Rand)(nil)
