package prng

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"time"
)

// Xoroshiro128PP implements the xoroshiro128++ generator, satisfying:
// 1. rand/v2.Source interface via the Uint64() method.
// 2. json.Marshaler/Unmarshaler interfaces for easy state saving.
type Xoroshiro128PP struct {
	S0 uint64 `json:"s0"`
	S1 uint64 `json:"s1"`
}

// Uint64 satisfies the math/rand/v2.Source interface.
// It generates the next 64-bit pseudo-random number.
func (x *Xoroshiro128PP) Uint64() uint64 {
	s0, s1 := x.S0, x.S1
	result := rotateLeft(s0+s1, 17) + s0

	s1 ^= s0
	x.S0 = rotateLeft(s0, 49) ^ s1 ^ (s1 << 21)
	x.S1 = rotateLeft(s1, 28)

	return result
}

// Seed initializes the generator's state with a single 64-bit seed.
// Uses SplitMix64 to expand the seed into the two state words.
func (x *Xoroshiro128PP) Seed(initialSeed uint64) {
	state := initialSeed

	mix := func() uint64 {
		state += 0x9e3779b97f4a7c15
		z := state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		return z ^ (z >> 31)
	}

	x.S0 = mix()
	x.S1 = mix()

	if x.S0|x.S1 == 0 {
		panic("assert(state != 0)")
	}
}

// NewXoroshiro128PP creates and seeds a new Xoroshiro128PP generator.
// It uses the current time in nanoseconds as the initial seed.
func NewXoroshiro128PP() *Xoroshiro128PP {
	rng := &Xoroshiro128PP{}
	rng.Seed(uint64(time.Now().UnixNano()))
	return rng
}

// MarshalJSON implements the json.Marshaler interface.
func (x *Xoroshiro128PP) MarshalJSON() ([]byte, error) {
	type alias Xoroshiro128PP
	return json.Marshal((*alias)(x))
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (x *Xoroshiro128PP) UnmarshalJSON(data []byte) error {
	type alias Xoroshiro128PP
	if err := json.Unmarshal(data, (*alias)(x)); err != nil {
		return err
	}

	if x.S0|x.S1 == 0 {
		return errors.New("cannot unmarshal xoroshiro state: all state words are zero")
	}

	return nil
}

// Rand returns a new *rand.Rand that uses this Xoroshiro128PP as its source.
func (x *Xoroshiro128PP) Rand() *rand.Rand {
	return rand.New(x)
}

func (x *Xoroshiro128PP) AppendBinary(b []byte) ([]byte, error) {
	panic("implement me!")
}

// MarshalBinary implements the encoding.BinaryMarshaler interface.
func (x *Xoroshiro128PP) MarshalBinary() ([]byte, error) {
	buf := make([]byte, 16)
	binary.LittleEndian.PutUint64(buf[0:8], x.S0)
	binary.LittleEndian.PutUint64(buf[8:16], x.S1)
	return buf, nil
}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface.
func (x *Xoroshiro128PP) UnmarshalBinary(data []byte) error {
	if len(data) != 16 {
		return errors.New("invalid xoroshiro128++ state size: expected 16 bytes")
	}
	x.S0 = binary.LittleEndian.Uint64(data[0:8])
	x.S1 = binary.LittleEndian.Uint64(data[8:16])
	if x.S0|x.S1 == 0 {
		return errors.New("cannot unmarshal xoroshiro state: all state words are zero")
	}
	return nil
}

// Xoroshiro256PP implements the xoroshiro256++ generator, satisfying:
// 1. rand/v2.Source interface via the Uint64() method.
// 2. json.Marshaler/Unmarshaler interfaces for easy state saving.
type Xoroshiro256PP struct {
	// State is the internal 256-bit state.
	// We use JSON tags to ensure the state is saved/loaded correctly.
	S0 uint64 `json:"s0"`
	S1 uint64 `json:"s1"`
	S2 uint64 `json:"s2"`
	S3 uint64 `json:"s3"`
}

// rotateLeft performs a 64-bit circular left shift.
func rotateLeft(x uint64, k int) uint64 {
	return (x << k) | (x >> (64 - k))
}

// Uint64 satisfies the math/rand/v2.Source interface.
// It generates the next 64-bit pseudo-random number.
func (x *Xoroshiro256PP) Uint64() uint64 {
	result := rotateLeft(x.S0+x.S3, 23) + x.S0

	// Update the state using the xorshift algorithm.
	t := x.S1 << 17
	x.S2 ^= x.S0
	x.S3 ^= x.S1
	x.S1 ^= x.S2
	x.S0 ^= x.S3
	x.S2 ^= t
	x.S3 = rotateLeft(x.S3, 45)

	return result
}

// Seed initializes the generator's state with a single 64-bit seed.
// We use a high-quality mixer (SplitMix64-like) to expand the single seed
// into the four required state words, which is essential for xoshiro.
func (x *Xoroshiro256PP) Seed(initialSeed uint64) {
	var state uint64 = initialSeed

	// Helper function for mixing the state
	mix := func() uint64 {
		state += 0x9e3779b97f4a7c15 // Golden ratio
		z := state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		return z ^ (z >> 31)
	}

	// Initialize all four state words
	x.S0 = mix()
	x.S1 = mix()
	x.S2 = mix()
	x.S3 = mix()

	if x.S0|x.S1|x.S2|x.S3 == 0 {
		panic("assert(state != 0)")
	}
}

// NewXoshiro256PP creates and seeds a new Xoshiro256PP generator.
// It uses the current time in nanoseconds as the initial seed.
func NewXoroshiro256PP() *Xoroshiro256PP {
	rng := &Xoroshiro256PP{}
	rng.Seed(uint64(time.Now().UnixNano()))
	return rng
}

// --- JSON Marshaler/Unmarshaler Implementation ---

// MarshalJSON implements the json.Marshaler interface.
func (x *Xoroshiro256PP) MarshalJSON() ([]byte, error) {
	type alias Xoroshiro256PP
	return json.Marshal((*alias)(x))
}

// UnmarshalJSON implements the json.Unmarshaler interface.
// It includes a basic validation to ensure the state isn't all zeros,
// as the xoshiro family must not have an all-zero state.
func (x *Xoroshiro256PP) UnmarshalJSON(data []byte) error {
	type alias Xoroshiro256PP
	if err := json.Unmarshal(data, (*alias)(x)); err != nil {
		return err
	}

	// Xoroshiro family generators require at least one state word to be non-zero.
	if x.S0|x.S1|x.S2|x.S3 == 0 {
		return errors.New("cannot unmarshal xoshiro state: all state words are zero")
	}

	return nil
}

// --- Example of wrapping with rand.New ---

// Rand returns a new *rand.Rand that uses this Xoshiro256PP as its source.
func (x *Xoroshiro256PP) Rand() *rand.Rand {
	return rand.New(x)
}

func (x *Xoroshiro256PP) AppendBinary(b []byte) ([]byte, error) {
	panic("implement me!")
}

// MarshalBinary implements the encoding.BinaryMarshaler interface.
func (x *Xoroshiro256PP) MarshalBinary() ([]byte, error) {
	buf := make([]byte, 32)
	binary.LittleEndian.PutUint64(buf[0:8], x.S0)
	binary.LittleEndian.PutUint64(buf[8:16], x.S1)
	binary.LittleEndian.PutUint64(buf[16:24], x.S2)
	binary.LittleEndian.PutUint64(buf[24:32], x.S3)
	return buf, nil
}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface.
func (x *Xoroshiro256PP) UnmarshalBinary(data []byte) error {
	if len(data) != 32 {
		return errors.New("invalid xoshiro256++ state size: expected 32 bytes")
	}
	x.S0 = binary.LittleEndian.Uint64(data[0:8])
	x.S1 = binary.LittleEndian.Uint64(data[8:16])
	x.S2 = binary.LittleEndian.Uint64(data[16:24])
	x.S3 = binary.LittleEndian.Uint64(data[24:32])
	if x.S0|x.S1|x.S2|x.S3 == 0 {
		return errors.New("cannot unmarshal xoshiro state: all state words are zero")
	}
	return nil
}
