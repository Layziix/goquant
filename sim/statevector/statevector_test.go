package statevector_test

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/layziix/goquant/circuit"
	"github.com/layziix/goquant/internal/approx"
	"github.com/layziix/goquant/sim/statevector"
)

func assertAmplitudes(t *testing.T, got, want []complex128) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d amplitudes, want %d", len(got), len(want))
	}
	for i := range want {
		if !approx.Equal(got[i], want[i]) {
			t.Errorf("amplitude %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestApply1OnZero(t *testing.T) {
	s := complex(1/math.Sqrt2, 0)
	tests := []struct {
		name string
		gate circuit.Matrix2
		want []complex128
	}{
		{"T does nothing to |0>", circuit.T(), []complex128{1, 0}},
		{"H makes |+>", circuit.H(), []complex128{s, s}},
		{"S does nothing to |0>", circuit.S(), []complex128{1, 0}},
		{"X flips |0> to |1>", circuit.X(), []complex128{0, 1}},
		{"Y flips |0> to |1> with phase", circuit.Y(), []complex128{0, 1i}},
		{"Z does nothing to |0>", circuit.Z(), []complex128{1, 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sv, err := statevector.New(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := sv.Apply1(test.gate, 0); err != nil {
				t.Fatal(err)
			}
			assertAmplitudes(t, sv.Amplitudes(), test.want)
		})
	}
}

func TestApply1OnOne(t *testing.T) {
	s := complex(1/math.Sqrt2, 0)
	tests := []struct {
		name string
		gate circuit.Matrix2
		want []complex128
	}{
		{"T adds a phase to |1>", circuit.T(), []complex128{0, s * (1 + 1i)}},
		{"H makes |->", circuit.H(), []complex128{s, -s}},
		{"S adds a phase to |1>", circuit.S(), []complex128{0, 1i}},
		{"X flips |1> to |0>", circuit.X(), []complex128{1, 0}},
		{"Y flips |1> to |0> with phase", circuit.Y(), []complex128{-1i, 0}},
		{"Z send |1> to -|1>", circuit.Z(), []complex128{0, -1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sv, err := statevector.New(1)
			if err != nil {
				t.Fatal(err)
			}
			if err = sv.Apply1(circuit.X(), 0); err != nil {
				t.Fatal(err)
			}
			if err = sv.Apply1(test.gate, 0); err != nil {
				t.Fatal(err)
			}
			assertAmplitudes(t, sv.Amplitudes(), test.want)
		})
	}
}

func TestHadamardIsSelfInverse(t *testing.T) {
	sv, err := statevector.New(1)
	if err != nil {
		t.Fatal(err)
	}

	if err := sv.Apply1(circuit.H(), 0); err != nil {
		t.Fatal(err)
	}
	if err := sv.Apply1(circuit.H(), 0); err != nil {
		t.Fatal(err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{1, 0})
}

func TestQubitOrdering(t *testing.T) {
	sv, err := statevector.New(2)
	if err != nil {
		t.Fatal(err)
	}

	if err := sv.Apply1(circuit.X(), 1); err != nil {
		t.Fatal(err)
	}

	assertAmplitudes(t, sv.Amplitudes(), []complex128{0, 0, 1, 0})
}

func TestNormInvariance(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 2))
	gates := []circuit.Matrix2{circuit.T(), circuit.H(), circuit.S(), circuit.X(), circuit.Y(), circuit.Z()}
	sv, err := statevector.New(4)
	if err != nil {
		t.Fatal(err)
	}

	for range 1_000 {
		if err := sv.Apply1(gates[r.IntN(len(gates))], r.IntN(4)); err != nil {
			t.Fatal(err)
		}
	}

	sum := 0.0
	for _, p := range sv.Probabilities() {
		sum += p
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Fatalf("incorrect norm: want 1, got %v", sum)
	}
}

func TestNewRejectsInvalidSizes(t *testing.T) {
	for _, n := range []int{-1, 0, statevector.MaxQubits + 1} {
		if _, err := statevector.New(n); !errors.Is(err, statevector.ErrQubitCount) {
			t.Errorf("New(%d) error = %v, want ErrQubitCount", n, err)
		}
	}
}

func TestApply1RejectsInvalidTargets(t *testing.T) {
	sv, err := statevector.New(2)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []int{-1, 2} { // 2 = NumQubits: the first invalid index
		if err := sv.Apply1(circuit.X(), target); !errors.Is(err, statevector.ErrQubitOutOfRange) {
			t.Errorf("Apply1(X, %d) error = %v, want ErrQubitOutOfRange", target, err)
		}
	}
}

func TestAmplitudeCopy(t *testing.T) {
	sv, err := statevector.New(1)
	if err != nil {
		t.Fatal(err)
	}

	ampl := sv.Amplitudes()
	ampl[1] = 1

	assertAmplitudes(t, sv.Amplitudes(), []complex128{1, 0})
}
