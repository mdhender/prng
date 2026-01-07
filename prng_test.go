package prng_test

import (
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/mdhender/prng"
)

func TestNew(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.New(src)
	if rng == nil {
		t.Fatal("New returned nil")
	}
}

func TestRandMethods(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.New(src)

	t.Run("Int", func(t *testing.T) {
		n := rng.Int()
		if n < 0 {
			t.Errorf("Int returned negative: %d", n)
		}
	})

	t.Run("IntN", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			n := rng.IntN(10)
			if n < 0 || n >= 10 {
				t.Errorf("IntN(10) returned %d, want [0,10)", n)
			}
		}
	})

	t.Run("Int32", func(t *testing.T) {
		n := rng.Int32()
		if n < 0 {
			t.Errorf("Int32 returned negative: %d", n)
		}
	})

	t.Run("Int32N", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			n := rng.Int32N(10)
			if n < 0 || n >= 10 {
				t.Errorf("Int32N(10) returned %d, want [0,10)", n)
			}
		}
	})

	t.Run("Int64", func(t *testing.T) {
		n := rng.Int64()
		if n < 0 {
			t.Errorf("Int64 returned negative: %d", n)
		}
	})

	t.Run("Int64N", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			n := rng.Int64N(10)
			if n < 0 || n >= 10 {
				t.Errorf("Int64N(10) returned %d, want [0,10)", n)
			}
		}
	})

	t.Run("Uint", func(t *testing.T) {
		_ = rng.Uint() // just ensure no panic
	})

	t.Run("Uint32", func(t *testing.T) {
		_ = rng.Uint32()
	})

	t.Run("Uint32N", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			n := rng.Uint32N(10)
			if n >= 10 {
				t.Errorf("Uint32N(10) returned %d, want [0,10)", n)
			}
		}
	})

	t.Run("Uint64", func(t *testing.T) {
		_ = rng.Uint64()
	})

	t.Run("Uint64N", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			n := rng.Uint64N(10)
			if n >= 10 {
				t.Errorf("Uint64N(10) returned %d, want [0,10)", n)
			}
		}
	})

	t.Run("UintN", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			n := rng.UintN(10)
			if n >= 10 {
				t.Errorf("UintN(10) returned %d, want [0,10)", n)
			}
		}
	})

	t.Run("Float32", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			f := rng.Float32()
			if f < 0 || f >= 1 {
				t.Errorf("Float32 returned %f, want [0,1)", f)
			}
		}
	})

	t.Run("Float64", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			f := rng.Float64()
			if f < 0 || f >= 1 {
				t.Errorf("Float64 returned %f, want [0,1)", f)
			}
		}
	})

	t.Run("ExpFloat64", func(t *testing.T) {
		f := rng.ExpFloat64()
		if f <= 0 {
			t.Errorf("ExpFloat64 returned %f, want > 0", f)
		}
	})

	t.Run("NormFloat64", func(t *testing.T) {
		_ = rng.NormFloat64() // can be any value, just ensure no panic
	})

	t.Run("Perm", func(t *testing.T) {
		perm := rng.Perm(10)
		if len(perm) != 10 {
			t.Errorf("Perm(10) returned slice of length %d", len(perm))
		}
		seen := make(map[int]bool)
		for _, v := range perm {
			if v < 0 || v >= 10 {
				t.Errorf("Perm(10) contains %d", v)
			}
			if seen[v] {
				t.Errorf("Perm(10) contains duplicate %d", v)
			}
			seen[v] = true
		}
	})

	t.Run("Shuffle", func(t *testing.T) {
		slice := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
		rng.Shuffle(len(slice), func(i, j int) {
			slice[i], slice[j] = slice[j], slice[i]
		})
		// Verify all elements still present
		seen := make(map[int]bool)
		for _, v := range slice {
			seen[v] = true
		}
		if len(seen) != 10 {
			t.Error("Shuffle lost elements")
		}
	})
}

func TestRead(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.New(src)

	buf := make([]byte, 32)
	n, err := rng.Read(buf)
	if err != nil {
		t.Fatalf("Read error: %v", err)
	}
	if n != 32 {
		t.Errorf("Read returned %d bytes, want 32", n)
	}

	// Verify not all zeros
	allZero := true
	for _, b := range buf {
		if b != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		t.Error("Read returned all zeros")
	}
}

func TestMarshalUnmarshal(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.New(src)

	// Generate some values to advance state
	for i := 0; i < 10; i++ {
		rng.IntN(100)
	}

	// Save state
	state, err := rng.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error: %v", err)
	}
	if len(state) == 0 {
		t.Fatal("MarshalBinary returned empty slice")
	}

	// Generate values after save
	val1 := rng.IntN(1000)
	val2 := rng.IntN(1000)
	val3 := rng.IntN(1000)

	// Restore state
	if err := rng.UnmarshalBinary(state); err != nil {
		t.Fatalf("UnmarshalBinary error: %v", err)
	}

	// Verify same values produced
	if got := rng.IntN(1000); got != val1 {
		t.Errorf("After restore: got %d, want %d", got, val1)
	}
	if got := rng.IntN(1000); got != val2 {
		t.Errorf("After restore: got %d, want %d", got, val2)
	}
	if got := rng.IntN(1000); got != val3 {
		t.Errorf("After restore: got %d, want %d", got, val3)
	}
}

func TestAppendBinary(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.New(src)

	prefix := []byte("prefix:")
	result, err := rng.AppendBinary(prefix)
	if err != nil {
		t.Fatalf("AppendBinary error: %v", err)
	}
	if len(result) <= len(prefix) {
		t.Error("AppendBinary did not append state")
	}
	if string(result[:len(prefix)]) != "prefix:" {
		t.Error("AppendBinary did not preserve prefix")
	}
}

func TestDeterminism(t *testing.T) {
	seed := [32]byte{42}

	src1 := rand.NewChaCha8(seed)
	rng1 := prng.New(src1)

	src2 := rand.NewChaCha8(seed)
	rng2 := prng.New(src2)

	for i := 0; i < 100; i++ {
		v1 := rng1.Uint64()
		v2 := rng2.Uint64()
		if v1 != v2 {
			t.Fatalf("Determinism failed at iteration %d: %d != %d", i, v1, v2)
		}
	}
}

func TestRandSatisfiesSource(t *testing.T) {
	src := rand.NewChaCha8([32]byte{})
	rng := prng.New(src)

	// Compile-time check is in prng.go, but verify at runtime too
	var _ rand.Source = rng
}

func TestNewConcurrent(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.NewConcurrent(src)
	if rng == nil {
		t.Fatal("NewConcurrent returned nil")
	}
}

func TestConcurrentRandMethods(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.NewConcurrent(src)

	t.Run("Int", func(t *testing.T) {
		n := rng.Int()
		if n < 0 {
			t.Errorf("Int returned negative: %d", n)
		}
	})

	t.Run("IntN", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			n := rng.IntN(10)
			if n < 0 || n >= 10 {
				t.Errorf("IntN(10) returned %d, want [0,10)", n)
			}
		}
	})

	t.Run("Float64", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			f := rng.Float64()
			if f < 0 || f >= 1 {
				t.Errorf("Float64 returned %f, want [0,1)", f)
			}
		}
	})

	t.Run("Uint64", func(t *testing.T) {
		_ = rng.Uint64()
	})

	t.Run("Perm", func(t *testing.T) {
		perm := rng.Perm(10)
		if len(perm) != 10 {
			t.Errorf("Perm(10) returned slice of length %d", len(perm))
		}
	})
}

func TestConcurrentRandStateOperations(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.NewConcurrent(src)

	for i := 0; i < 10; i++ {
		rng.IntN(100)
	}

	state, err := rng.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error: %v", err)
	}

	val1 := rng.IntN(1000)
	val2 := rng.IntN(1000)

	if err := rng.UnmarshalBinary(state); err != nil {
		t.Fatalf("UnmarshalBinary error: %v", err)
	}

	if got := rng.IntN(1000); got != val1 {
		t.Errorf("After restore: got %d, want %d", got, val1)
	}
	if got := rng.IntN(1000); got != val2 {
		t.Errorf("After restore: got %d, want %d", got, val2)
	}
}

func TestConcurrentAccess(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.NewConcurrent(src)

	var wg sync.WaitGroup
	const goroutines = 10
	const iterations = 1000

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				rng.IntN(100)
			}
		}()
	}

	wg.Wait()
}

func TestConcurrentSatisfiesGenerator(t *testing.T) {
	src := rand.NewChaCha8([32]byte{})
	rng := prng.NewConcurrent(src)

	var _ prng.Generator = rng
	var _ rand.Source = rng
}

func TestGeneratorInterface(t *testing.T) {
	seed := [32]byte{42}

	src1 := rand.NewChaCha8(seed)
	var g1 prng.Generator = prng.New(src1)

	src2 := rand.NewChaCha8(seed)
	var g2 prng.Generator = prng.NewConcurrent(src2)

	for i := 0; i < 100; i++ {
		v1 := g1.IntN(1000)
		v2 := g2.IntN(1000)
		if v1 != v2 {
			t.Fatalf("Generator outputs differ at iteration %d: Rand=%d, ConcurrentRand=%d", i, v1, v2)
		}
	}
}

func TestConcurrentRandRead(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.NewConcurrent(src)

	buf := make([]byte, 32)
	n, err := rng.Read(buf)
	if err != nil {
		t.Fatalf("Read error: %v", err)
	}
	if n != len(buf) {
		t.Fatalf("Read returned %d, want %d", n, len(buf))
	}

	allZero := true
	for _, b := range buf {
		if b != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		t.Error("Read returned all zeros")
	}
}

func TestReadEdgeCases(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.New(src)

	t.Run("ZeroLength", func(t *testing.T) {
		buf := []byte{}
		n, err := rng.Read(buf)
		if err != nil {
			t.Fatalf("Read error: %v", err)
		}
		if n != 0 {
			t.Fatalf("Read returned %d, want 0", n)
		}
	})

	t.Run("ShortBuffer", func(t *testing.T) {
		buf := make([]byte, 3)
		n, err := rng.Read(buf)
		if err != nil {
			t.Fatalf("Read error: %v", err)
		}
		if n != 3 {
			t.Fatalf("Read returned %d, want 3", n)
		}
	})

	t.Run("ExactlyEightBytes", func(t *testing.T) {
		buf := make([]byte, 8)
		n, err := rng.Read(buf)
		if err != nil {
			t.Fatalf("Read error: %v", err)
		}
		if n != 8 {
			t.Fatalf("Read returned %d, want 8", n)
		}
	})
}

func TestConcurrentRandAppendBinary(t *testing.T) {
	src := rand.NewChaCha8([32]byte{1, 2, 3})
	rng := prng.NewConcurrent(src)

	prefix := []byte("prefix:")
	result, err := rng.AppendBinary(prefix)
	if err != nil {
		t.Fatalf("AppendBinary error: %v", err)
	}
	if len(result) <= len(prefix) {
		t.Error("AppendBinary did not append state")
	}
	if string(result[:len(prefix)]) != "prefix:" {
		t.Error("AppendBinary did not preserve prefix")
	}
}

func TestRandChild(t *testing.T) {
	src := rand.NewPCG(12345, 67891)
	rng := prng.New(src)

	child := rng.Child()
	if child == nil {
		t.Fatal("Child returned nil")
	}

	_ = child.Uint64()
}

func TestRandChildProducesDifferentSequence(t *testing.T) {
	src := rand.NewPCG(12345, 67891)
	rng := prng.New(src)

	child := rng.Child()

	parentVals := make([]uint64, 10)
	childVals := make([]uint64, 10)

	for i := 0; i < 10; i++ {
		parentVals[i] = rng.Uint64()
		childVals[i] = child.Uint64()
	}

	matches := 0
	for i := 0; i < 10; i++ {
		if parentVals[i] == childVals[i] {
			matches++
		}
	}
	if matches == 10 {
		t.Error("Child produces identical sequence to parent")
	}
}

func TestRandChildrenAreDifferent(t *testing.T) {
	src := rand.NewPCG(12345, 67891)
	rng := prng.New(src)

	child1 := rng.Child()
	child2 := rng.Child()

	for i := 0; i < 10; i++ {
		v1 := child1.Uint64()
		v2 := child2.Uint64()
		if v1 == v2 {
			t.Errorf("Children produced same value at iteration %d: %d", i, v1)
		}
	}
}

func TestRandChildDeterminism(t *testing.T) {
	src1 := rand.NewPCG(12345, 67891)
	rng1 := prng.New(src1)

	src2 := rand.NewPCG(12345, 67891)
	rng2 := prng.New(src2)

	child1 := rng1.Child()
	child2 := rng2.Child()

	for i := 0; i < 100; i++ {
		v1 := child1.Uint64()
		v2 := child2.Uint64()
		if v1 != v2 {
			t.Fatalf("Child determinism failed at iteration %d: %d != %d", i, v1, v2)
		}
	}
}

func TestConcurrentRandChild(t *testing.T) {
	src := rand.NewPCG(12345, 67891)
	rng := prng.NewConcurrent(src)

	child := rng.Child()
	if child == nil {
		t.Fatal("Child returned nil")
	}

	_ = child.Uint64()
}

func TestConcurrentRandChildrenAreDifferent(t *testing.T) {
	src := rand.NewPCG(12345, 67891)
	rng := prng.NewConcurrent(src)

	child1 := rng.Child()
	child2 := rng.Child()

	for i := 0; i < 10; i++ {
		v1 := child1.Uint64()
		v2 := child2.Uint64()
		if v1 == v2 {
			t.Errorf("Children produced same value at iteration %d: %d", i, v1)
		}
	}
}

func TestChildConsistencyBetweenRandAndConcurrent(t *testing.T) {
	src1 := rand.NewPCG(12345, 67891)
	rng := prng.New(src1)

	src2 := rand.NewPCG(12345, 67891)
	crng := prng.NewConcurrent(src2)

	child := rng.Child()
	cchild := crng.Child()

	for i := 0; i < 100; i++ {
		v1 := child.Uint64()
		v2 := cchild.Uint64()
		if v1 != v2 {
			t.Fatalf("Rand.Child and ConcurrentRand.Child differ at iteration %d: %d != %d", i, v1, v2)
		}
	}
}

func TestChildConcurrentAccess(t *testing.T) {
	src := rand.NewPCG(12345, 67891)
	rng := prng.NewConcurrent(src)

	var wg sync.WaitGroup
	const goroutines = 10

	children := make([]*prng.ConcurrentRand, goroutines)
	var mu sync.Mutex

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			child := rng.Child()
			mu.Lock()
			children[idx] = child
			mu.Unlock()
		}(g)
	}

	wg.Wait()

	for i, c := range children {
		if c == nil {
			t.Errorf("Child %d is nil", i)
		}
	}
}
